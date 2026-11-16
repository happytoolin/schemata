package schemata

import (
	"encoding/json/jsontext"
	json "encoding/json/v2"
	"errors"
	"fmt"
	"maps"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// schemaBase is the base URI of a root schema without $id.
const schemaBase = "https://schemata.invalid/schema.json"

// schemaRef is a $ref resolved against its base URI.
type schemaRef struct {
	text     string // As written.
	resource string // Absolute URI without the fragment.
	fragment string // Decoded fragment: empty, a JSON Pointer, or an anchor name.

	// recursive marks a $recursiveRef in c.dynamicRefs.
	recursive bool
	// named marks a v1 $dynamicRef in c.dynamicRefs. Fragment is the name of
	// a $dynamicAnchor, and resource is the base URI. It has no initial target.
	named bool
}

// schemaDocuments loads each remote document at most once in one Compile call.
type schemaDocuments struct {
	load      func(uri string) ([]byte, error) // CompileOptions.Loader.
	dialect   *schemaDraft                     // CompileOptions.DefaultDialect.
	previewV1 bool                             // CompileOptions.PreviewV1.
	done      map[string]schemaDocument        // By absolute URI.
	metas     map[string]schemaMeta            // Custom meta-schemas by URI.
}

type schemaDocument struct {
	raw []byte
	err error
}

// errNoLoader marks a remote document that Compile cannot load, because
// CompileOptions.Loader is nil.
var errNoLoader = errors.New("no Loader")

// get returns the document at uri: an embedded meta-schema, or the Loader
// result. It calls the Loader once for each URI.
func (d *schemaDocuments) get(uri string) ([]byte, error) {
	if doc, ok := d.done[uri]; ok {
		return doc.raw, doc.err
	}
	doc := schemaDocument{err: errNoLoader}
	if raw, ok := metaSchemaFile(uri); ok {
		doc = schemaDocument{raw: raw}
	} else if d.load != nil {
		doc.raw, doc.err = d.load(uri)
	}
	d.done[uri] = doc
	return doc.raw, doc.err
}

// newSchemaCompiler returns a compiler for a root document with the base URI
// rootURI.
func newSchemaCompiler(documents *schemaDocuments, rootURI string) schemaCompiler {
	base, _ := url.Parse(rootURI)
	return schemaCompiler{
		documents:   documents,
		dialect:     documents.dialect.uri,
		draft:       documents.dialect,
		vocab:       documents.dialect.vocab,
		nodes:       map[string]*schemaNode{},
		refs:        map[string]schemaRef{},
		dynamicRefs: map[string]schemaRef{},
		resources:   map[string]string{rootURI: ""},
		anchors:     map[string]string{},
		dynamic:     map[string]string{},
		resourceOf:  map[*schemaNode]string{},
		detached:    map[string]schemaDetached{},
		parts:       map[string]detachedPart{},
		base:        base,
	}
}

// schemaValueKeywords lists the known keywords whose values are not schemas,
// but can hold one. With CompileOptions.IgnoreUnknown, a $ref can compile a
// part of their values.
var schemaValueKeywords = map[string]bool{"examples": true, "default": true, "enum": true, "const": true}

// schemaDetached is a keyword value that compileNode does not compile as a
// schema, with the state that compileNode had at that keyword.
type schemaDetached struct {
	raw      jsontext.Value
	base     *url.URL
	document string
	dialect  string
	draft    *schemaDraft
	vocab    schemaVocab
	depth    int // Nesting of the schema that has the keyword.
}

// detach records the value of an ignored keyword or of a keyword in
// schemaValueKeywords, when CompileOptions.IgnoreUnknown is true.
func (c *schemaCompiler) detach(path string, raw jsontext.Value, depth int) {
	if c.ignore {
		c.detached[path] = schemaDetached{raw: raw, base: c.base, document: c.document, dialect: c.dialect, draft: c.draft, vocab: c.vocab, depth: depth}
	}
}

// compileDetached compiles each part of a detached value that a reference
// names with a JSON Pointer. The specification leaves such references
// undefined. With CompileOptions.IgnoreUnknown, Schemata compiles the part with the
// base URI and the dialect of the schema that has the keyword. It reports
// whether it compiled a part.
//
// Each call is one round. It reads the $ref references in path order, then
// the $dynamicRef references in path order. A reference that a part adds waits
// for the next round of its kind, so the order of the parts, and the base URI
// of each part, do not depend on when a reference was found. A round reads
// only the references that can still compile a part.
func (c *schemaCompiler) compileDetached() (bool, error) {
	compiled := false
	for i, refs := range []map[string]schemaRef{c.refs, c.dynamicRefs} {
		open := c.refList(c.open[i], i, &c.openRead[i])
		kept := open[:0]
		for _, path := range open {
			done, err := c.compileDetachedPart(refs[path])
			if err != nil {
				return false, err
			}
			compiled = compiled || done
			if !c.refSettled(refs[path]) {
				kept = append(kept, path)
			}
		}
		c.open[i] = kept
	}
	return compiled, nil
}

// refSettled reports whether ref can no longer compile a part of a detached
// value: its fragment is not a JSON Pointer, or the part is already a schema.
func (c *schemaCompiler) refSettled(ref schemaRef) bool {
	if !strings.HasPrefix(ref.fragment, "/") || !jsontext.Pointer(ref.fragment).IsValid() {
		return true
	}
	resource, ok := c.resources[ref.resource]
	return ok && c.nodes[resource+ref.fragment] != nil
}

// addRef records the path of a $ref, or of a $dynamicRef when dynamic is true.
func (c *schemaCompiler) addRef(path string, dynamic bool) {
	i := 0
	if dynamic {
		i = 1
	}
	c.added[i] = append(c.added[i], path)
}

// refList returns the paths in list and the paths of kind i that addRef
// recorded after position *read, in path order. It moves *read to the end.
func (c *schemaCompiler) refList(list []string, i int, read *int) []string {
	list = append(list, c.added[i][*read:]...)
	*read = len(c.added[i])
	slices.Sort(list)
	return slices.Compact(list)
}

// compileDetachedPart compiles the part of a detached value that the JSON
// Pointer fragment of ref names, unless that part is already a schema. It
// reports whether it compiled the part.
func (c *schemaCompiler) compileDetachedPart(ref schemaRef) (bool, error) {
	resource, ok := c.resources[ref.resource]
	if !ok || !strings.HasPrefix(ref.fragment, "/") || !jsontext.Pointer(ref.fragment).IsValid() {
		return false, nil
	}
	target := resource + ref.fragment
	if c.nodes[target] != nil {
		return false, nil
	}
	// The nearest detached value at or above the target holds it.
	at := target
	for {
		if _, ok := c.detached[at]; ok || len(at) <= len(resource) {
			break
		}
		at = at[:strings.LastIndexByte(at, '/')]
	}
	d, ok := c.detached[at]
	if !ok {
		return false, nil
	}
	raw, ok := c.detachedValue(at, d.raw, jsontext.Pointer(target[len(at):]))
	if !ok {
		return false, nil
	}
	base, document, dialect, draft, vocab := c.base, c.document, c.dialect, c.draft, c.vocab
	c.base, c.document, c.dialect, c.draft, c.vocab = d.base, d.document, d.dialect, d.draft, d.vocab
	_, err := c.compileNode(raw, target, d.depth+1)
	c.base, c.document, c.dialect, c.draft, c.vocab = base, document, dialect, draft, vocab
	if err != nil {
		return false, err
	}
	return true, nil
}

// detachedPart is a decoded object or array of a detached value.
type detachedPart struct {
	kind    jsontext.Kind // '{' or '[' when the value decodes, else 0.
	members map[string]jsontext.Value
	items   []jsontext.Value
}

// detachedValue returns the part of raw, the detached value at path, that
// pointer names. It decodes each object or array once for all references.
func (c *schemaCompiler) detachedValue(path string, raw jsontext.Value, pointer jsontext.Pointer) (jsontext.Value, bool) {
	for token := range pointer.Tokens() {
		var ok bool
		if raw, ok = c.detachedPart(path, raw).child(token); !ok {
			return nil, false
		}
		path = pointerChild(path, token)
	}
	return raw, true
}

// detachedPart returns the decoded form of raw, the detached value at path.
func (c *schemaCompiler) detachedPart(path string, raw jsontext.Value) detachedPart {
	part, seen := c.parts[path]
	if seen {
		return part
	}
	switch raw.Kind() {
	case '{':
		if json.Unmarshal(raw, &part.members) == nil {
			part.kind = '{'
		}
	case '[':
		if json.Unmarshal(raw, &part.items) == nil {
			part.kind = '['
		}
	}
	c.parts[path] = part
	return part
}

// child returns the member or item of p that token names.
func (p detachedPart) child(token string) (jsontext.Value, bool) {
	switch p.kind {
	case '{':
		v, ok := p.members[token]
		return v, ok
	case '[':
		i, err := strconv.Atoi(token)
		if err == nil && i >= 0 && i < len(p.items) && token == strconv.Itoa(i) {
			return p.items[i], true
		}
	}
	return nil, false
}

// resolveURI resolves ref against the current base URI. v1 uses IRIs, and
// the result then has the URI form of each non-ASCII character.
func (c *schemaCompiler) resolveURI(ref string) (*url.URL, error) {
	u, err := url.Parse(ref)
	if _, ok := uriText(ref, c.draft == draftV1); err != nil || !ok {
		if c.draft == draftV1 {
			return nil, errors.New("expected an IRI reference")
		}
		return nil, errors.New("expected a URI reference")
	}
	// RFC 3986 does not define a relative path against a base such as a URN.
	if c.base.Opaque != "" && !u.IsAbs() && (u.Path != "" || u.Host != "") {
		return nil, fmt.Errorf("cannot resolve %q against %q", ref, c.base)
	}
	return c.base.ResolveReference(u), nil
}

// identify registers the schema at path as a resource with the $id in value,
// and returns its base URI. Before draft 6, the keyword is id.
func (c *schemaCompiler) identify(value jsontext.Value, path string) (*url.URL, error) {
	key := c.draft.idKeyword()
	var id string
	if value.Kind() != '"' || json.Unmarshal(value, &id) != nil {
		return nil, fmt.Errorf("schema %s/%s: expected a string", path, key)
	}
	// Before v1, an empty fragment is allowed. Dropping it makes the URI match
	// references.
	if c.draft != draftV1 {
		id = strings.TrimSuffix(id, "#")
	}
	if c.draft.version < 2019 {
		if name, ok := strings.CutPrefix(id, "#"); ok {
			_, err := c.anchor(name, path, path+"/"+key)
			return c.base, err
		}
	}
	if strings.Contains(id, "#") {
		if c.draft.version < 2019 {
			return nil, fmt.Errorf("schema %s/%s: expected no fragment, or only a fragment", path, key)
		}
		return nil, fmt.Errorf("schema %s/%s: expected no fragment", path, key)
	}
	base, err := c.resolveURI(id)
	if err != nil {
		return nil, fmt.Errorf("schema %s/%s: %w", path, key, err)
	}
	if p, ok := c.resources[base.String()]; ok && p != path {
		return nil, fmt.Errorf("schema %s/%s: duplicate resource %q", path, key, base)
	}
	c.resources[base.String()] = path
	return base, nil
}

// anchor registers the schema at path with the anchor name in the current
// resource, and returns the anchor URI. Where is the path of the keyword.
// Before 2019-09, a $id with only a fragment names an anchor.
func (c *schemaCompiler) anchor(name, path, where string) (string, error) {
	if !anchorName(name, c.draft.version) {
		if c.draft.version < 2020 {
			return "", fmt.Errorf("schema %s: expected a name that starts with a letter", where)
		}
		return "", fmt.Errorf("schema %s: expected a name that starts with a letter or underscore", where)
	}
	uri := c.baseString() + "#" + name
	if _, ok := c.anchors[uri]; ok {
		return "", fmt.Errorf("schema %s: duplicate anchor in the same resource", where)
	}
	c.anchors[uri] = path
	return uri, nil
}

// uriReference reports whether s is an RFC 3986 URI-reference. net/url
// accepts more, such as the host in "//::".
func uriReference(s string) bool {
	_, ok := uriText(s, false)
	return ok
}

// uriText checks s as an RFC 3986 URI-reference, or as an RFC 3987
// IRI-reference when iri is true. Scheme reports whether s has a scheme.
func uriText(s string, iri bool) (scheme, ok bool) {
	var wide, wideQuery func(rune) bool
	if iri {
		wide = ucschar
		wideQuery = func(r rune) bool { return ucschar(r) || iprivate(r) }
	}
	rest, fragment, hasFragment := strings.Cut(s, "#")
	rest, query, hasQuery := strings.Cut(rest, "?")
	if hasFragment && !uriChars(fragment, "/?:@", wide) || hasQuery && !uriChars(query, "/?:@", wideQuery) {
		return false, false
	}
	// A colon before the first slash ends a scheme. A relative reference
	// cannot have a colon in its first segment.
	if i := strings.IndexAny(rest, ":/"); i >= 0 && rest[i] == ':' {
		if !uriScheme(rest[:i]) {
			return false, false
		}
		rest, scheme = rest[i+1:], true
	}
	if authority, ok := strings.CutPrefix(rest, "//"); ok {
		rest = ""
		if i := strings.IndexByte(authority, '/'); i >= 0 {
			authority, rest = authority[:i], authority[i:]
		}
		if !uriAuthority(authority, wide) {
			return false, false
		}
	}
	return scheme, uriChars(rest, "/:@", wide)
}

// uriScheme checks an RFC 3986 scheme: a letter, then letters, digits, "+",
// "-", and ".".
func uriScheme(s string) bool {
	for i, c := range s {
		if !('a' <= c && c <= 'z' || 'A' <= c && c <= 'Z' || i > 0 && ('0' <= c && c <= '9' || c == '+' || c == '-' || c == '.')) {
			return false
		}
	}
	return s != ""
}

// uriAuthority checks an RFC 3986 authority: an optional userinfo and "@", a
// host, and an optional ":" and port. Wide is as for uriChars.
func uriAuthority(authority string, wide func(rune) bool) bool {
	if i := strings.LastIndexByte(authority, '@'); i >= 0 {
		if !uriChars(authority[:i], ":", wide) {
			return false
		}
		authority = authority[i+1:]
	}
	host, port := authority, ""
	if strings.HasPrefix(host, "[") {
		end := strings.IndexByte(host, ']')
		if end < 0 || !ipLiteral(host[1:end]) {
			return false
		}
		host, port = "", host[end+1:]
	} else if i := strings.LastIndexByte(host, ':'); i >= 0 {
		host, port = host[:i], host[i:]
	}
	if !uriChars(host, "", wide) || port != "" && strings.Trim(port[1:], "0123456789") != "" || port != "" && port[0] != ':' {
		return false
	}
	return true
}

// ipLiteral checks the text between the brackets of an RFC 3986 IP-literal: an
// IPv6 address, or IPvFuture.
func ipLiteral(s string) bool {
	if s != "" && (s[0] == 'v' || s[0] == 'V') {
		version, rest, ok := strings.Cut(s[1:], ".")
		return ok && version != "" && strings.Trim(version, "0123456789abcdefABCDEF") == "" &&
			rest != "" && !strings.Contains(rest, "%") && uriChars(rest, ":", nil)
	}
	return formatIPv6(s)
}

// uriChars reports whether s has only unreserved characters, sub-delimiters,
// percent escapes, and the bytes in extra. When wide is not nil, it also allows
// each non-ASCII character that wide accepts.
func uriChars(s, extra string, wide func(rune) bool) bool {
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case 'a' <= c && c <= 'z', 'A' <= c && c <= 'Z', '0' <= c && c <= '9', strings.IndexByte("-._~!$&'()*+,;="+extra, c) >= 0:
		case c == '%' && i+2 < len(s) && hexDigit(s[i+1]) && hexDigit(s[i+2]):
			i += 2
		case c >= utf8.RuneSelf && wide != nil:
			r, size := utf8.DecodeRuneInString(s[i:])
			if !wide(r) {
				return false
			}
			i += size - 1
		default:
			return false
		}
	}
	return true
}

// anchorName reports whether name is a valid $anchor value. Before 2020-12, a
// name starts with a letter, and later characters can also be colons. In v1, a
// name is an XML NCName, so it can also have non-ASCII letters.
func anchorName(name string, version int) bool {
	for i, r := range name {
		if version > 2020 && r >= utf8.RuneSelf && ncNameRune(r, i) {
			continue
		}
		if !anchorRune(r, i, version < 2020) {
			return false
		}
	}
	return name != "" && utf8.ValidString(name)
}

// anchorRune reports whether r can be at index i of an anchor name. Old
// selects the rule before 2020-12.
func anchorRune(r rune, i int, old bool) bool {
	return 'a' <= r && r <= 'z' || 'A' <= r && r <= 'Z' || r == '_' && (i > 0 || !old) || i > 0 && (r == '-' || r == '.' || '0' <= r && r <= '9' || r == ':' && old)
}

// ncNameRune reports whether the non-ASCII r can be at index i of an XML
// NCName.
func ncNameRune(r rune, i int) bool {
	return ncNameStart(r) || i > 0 && (r == 0xB7 || 0x300 <= r && r <= 0x36F || 0x203F <= r && r <= 0x2040)
}

// ncNameStart reports whether the non-ASCII r can start an XML NCName.
func ncNameStart(r rune) bool { return unicode.Is(ncNameStartRanges, r) }

// ncNameStartRanges has the non-ASCII characters that can start an XML NCName.
var ncNameStartRanges = &unicode.RangeTable{
	R16: []unicode.Range16{
		{Lo: 0xC0, Hi: 0xD6, Stride: 1},
		{Lo: 0xD8, Hi: 0xF6, Stride: 1},
		{Lo: 0xF8, Hi: 0x2FF, Stride: 1},
		{Lo: 0x370, Hi: 0x37D, Stride: 1},
		{Lo: 0x37F, Hi: 0x1FFF, Stride: 1},
		{Lo: 0x200C, Hi: 0x200D, Stride: 1},
		{Lo: 0x2070, Hi: 0x218F, Stride: 1},
		{Lo: 0x2C00, Hi: 0x2FEF, Stride: 1},
		{Lo: 0x3001, Hi: 0xD7FF, Stride: 1},
		{Lo: 0xF900, Hi: 0xFDCF, Stride: 1},
		{Lo: 0xFDF0, Hi: 0xFFFD, Stride: 1},
	},
	R32: []unicode.Range32{
		{Lo: 0x10000, Hi: 0xEFFFF, Stride: 1},
	},
	LatinOffset: 2,
}

// loadRemote compiles the remote document of each reference to a URI that no
// compiled resource defines. A loaded document can define more than one
// resource and can refer to more documents. Each round loads the missing URIs
// in path order of their references. An earlier document of the round can
// define a later URI, which is then not loaded. A load error does not stop the
// loop, because a later document can still define the URI. resolve reports it.
func (c *schemaCompiler) loadRemote() error {
	tried := map[string]bool{}
	for {
		missing := c.missingResources(tried)
		if len(missing) == 0 {
			return nil
		}
		for _, uri := range missing {
			if _, ok := c.resources[uri]; ok {
				continue
			}
			raw, err := c.documents.get(uri)
			if err != nil {
				continue
			}
			if err := c.compileDocument(uri, raw); err != nil {
				return err
			}
		}
	}
}

// missingResources returns the resource URI of each reference, in path order,
// that no compiled resource defines and that tried does not hold. It adds the
// URIs to tried. It reads each reference again only while its URI is missing.
func (c *schemaCompiler) missingResources(tried map[string]bool) []string {
	var missing []string
	for i, refs := range []map[string]schemaRef{c.refs, c.dynamicRefs} {
		list := c.refList(c.missing[i], i, &c.missingRead[i])
		kept := list[:0]
		for _, path := range list {
			uri := refs[path].resource
			if _, ok := c.resources[uri]; ok {
				continue
			}
			kept = append(kept, path)
			if !tried[uri] {
				tried[uri] = true
				missing = append(missing, uri)
			}
		}
		c.missing[i] = kept
	}
	return missing
}

// compileDocument compiles a remote document. Its paths start with the URI
// and "#", so that they differ from the paths of every other document. The
// URI also identifies the document root, as its initial base URI.
func (c *schemaCompiler) compileDocument(uri string, raw []byte) error {
	base, err := url.Parse(uri)
	if err != nil {
		return err
	}
	outer, document, dialect, draft, vocab := c.base, c.document, c.dialect, c.draft, c.vocab
	defer func() { c.base, c.document, c.dialect, c.draft, c.vocab = outer, document, dialect, draft, vocab }()
	path := uri + "#"
	d := c.documents.dialect
	c.base, c.document, c.dialect, c.draft, c.vocab = base, path, d.uri, d, d.vocab
	c.resources[uri] = path
	c.allowPaths(raw)
	_, err = c.compileNode(raw, path, 0)
	return err
}

// resolve sets the ref of each schema with $ref or $dynamicRef to its target.
// A $dynamicRef gets its initial target, which bindDynamic can replace.
func (c *schemaCompiler) resolve() error {
	for _, refs := range []struct {
		keyword string
		refs    map[string]schemaRef
	}{{"$ref", c.refs}, {"$dynamicRef", c.dynamicRefs}} {
		for _, path := range slices.Sorted(maps.Keys(refs.refs)) {
			ref := refs.refs[path]
			if ref.named {
				continue
			}
			where := path + "/" + refs.keyword
			if ref.recursive {
				where = path + "/$recursiveRef"
			}
			target, err := c.refTarget(ref, where)
			if err != nil {
				return err
			}
			c.nodes[path].ref = target
		}
	}
	paths := slices.Sorted(maps.Keys(c.nodes))
	nodes := make([]*schemaNode, len(paths))
	for i, path := range paths {
		nodes[i] = c.nodes[path]
	}
	return checkInPlace(nodes, paths)
}

// refTarget returns the schema that ref targets. Where is the path of the
// reference keyword, for errors.
func (c *schemaCompiler) refTarget(ref schemaRef, where string) (*schemaNode, error) {
	resource, ok := c.resources[ref.resource]
	if !ok {
		_, err := c.documents.get(ref.resource)
		if errors.Is(err, errNoLoader) {
			return nil, fmt.Errorf("schema %s: remote reference %q needs CompileOptions.Loader", where, ref.text)
		}
		return nil, fmt.Errorf("schema %s: load %q: %w", where, ref.resource, err)
	}
	target := resource
	switch {
	case strings.HasPrefix(ref.fragment, "/"):
		if !jsontext.Pointer(ref.fragment).IsValid() {
			return nil, fmt.Errorf("schema %s: invalid JSON Pointer in %q", where, ref.text)
		}
		target += ref.fragment
	case ref.fragment != "":
		if target, ok = c.anchors[ref.resource+"#"+ref.fragment]; !ok {
			return nil, fmt.Errorf("schema %s: anchor in %q not found", where, ref.text)
		}
	}
	if c.nodes[target] == nil {
		return nil, fmt.Errorf("schema %s: target %q is not a supported schema location", where, ref.text)
	}
	return c.nodes[target], nil
}

// inPlace appends the schemas that n applies to its own value.
func (n *schemaNode) inPlace(dst []*schemaNode) []*schemaNode {
	if n.ref != nil {
		dst = append(dst, n.ref)
	}
	dst = append(dst, n.allOf...)
	dst = append(dst, n.anyOf...)
	dst = append(dst, n.oneOf...)
	dst = append(dst, n.typeSchemas...)
	if n.disallow != nil {
		dst = n.disallow.inPlace(dst)
	}
	for _, sub := range []*schemaNode{n.not, n.ifNode, n.thenNode, n.elseNode} {
		if sub != nil {
			dst = append(dst, sub)
		}
	}
	for _, dep := range n.dependents {
		dst = append(dst, dep.node)
	}
	return dst
}

// checkInPlace rejects a cycle of schemas that apply to the same value, such as
// $ref and allOf edges, because it never advances into a child value. Cycles
// through properties or items are valid recursive data schemas. Chains of
// in-place schemas are limited to 256 edges. Paths name the nodes in errors.
func checkInPlace(nodes []*schemaNode, paths []string) error {
	const visiting = -1
	depth := map[*schemaNode]int{}
	var visit func(n *schemaNode) int
	visit = func(n *schemaNode) int {
		if d, ok := depth[n]; ok {
			return d
		}
		depth[n] = visiting
		longest := 0
		for _, next := range n.inPlace(nil) {
			d := visit(next)
			if d == visiting {
				return visiting
			}
			longest = max(longest, d+1)
		}
		depth[n] = longest
		return longest
	}
	for i, n := range nodes {
		switch d := visit(n); {
		case d == visiting:
			return fmt.Errorf("schema %s: cycle of schemas that apply to the same value", paths[i])
		case d > 256:
			return fmt.Errorf("schema %s: chain of schemas that apply to the same value exceeds 256", paths[i])
		}
	}
	return nil
}

// compileRef reads $ref, $dynamicRef, or $recursiveRef. resolve finds the
// target after Compile reads every document.
func (c *schemaCompiler) compileRef(s *nodeState, k schemaKeyword) error {
	var ref string
	if k.value.Kind() != '"' || json.Unmarshal(k.value, &ref) != nil {
		return k.invalid("expected a string")
	}
	if _, ok := s.fields["$ref"]; ok && k.name != "$ref" {
		return k.invalid(k.name + " with $ref in the same schema is not supported")
	}
	// The specification defines $recursiveRef only for "#".
	if k.name == "$recursiveRef" && ref != "#" {
		return k.invalid(`expected "#"`)
	}
	// In v1, $dynamicRef holds the name of a $dynamicAnchor, not a URI. The
	// test suite writes the name after "#".
	if k.name == "$dynamicRef" && c.draft == draftV1 {
		name := strings.TrimPrefix(ref, "#")
		if !anchorName(name, c.draft.version) {
			return k.invalid("expected an anchor name")
		}
		c.dynamicRefs[s.path] = schemaRef{text: ref, resource: c.baseString(), fragment: name, named: true}
		c.addRef(s.path, true)
		s.hasRef = true
		return nil
	}
	target, err := c.resolveURI(ref)
	if err != nil {
		return k.invalid(err.Error())
	}
	fragment := target.Fragment
	target.Fragment, target.RawFragment = "", ""
	refs := c.refs
	if k.name != "$ref" {
		refs = c.dynamicRefs
	}
	resource := target.String()
	if resource == draftV1.uri {
		resource = metaV1
	}
	refs[s.path] = schemaRef{text: ref, resource: resource, fragment: fragment, recursive: k.name == "$recursiveRef"}
	c.addRef(s.path, k.name != "$ref")
	s.hasRef = true
	return nil
}

// compileAnchor reads $anchor, $dynamicAnchor, or $recursiveAnchor.
func (c *schemaCompiler) compileAnchor(s *nodeState, k schemaKeyword) error {
	if k.name == "$recursiveAnchor" {
		if k.value.Kind() != 't' && k.value.Kind() != 'f' {
			return k.invalid("expected a boolean")
		}
		// A $recursiveRef can target only a resource root. The specification
		// leaves true elsewhere unclear, so Schemata rejects it.
		if _, ok := s.fields["$id"]; k.value.Kind() == 't' && !ok && s.path != c.document {
			return k.invalid("expected true only at the root of a resource")
		}
		if k.value.Kind() == 't' {
			c.dynamic[c.baseString()+"#"] = s.path
		}
		return nil
	}
	var name string
	if k.value.Kind() != '"' || json.Unmarshal(k.value, &name) != nil {
		return k.invalid("expected a string")
	}
	// In v1, a $dynamicAnchor is not a fragment, so only a $dynamicRef finds
	// it.
	if k.name == "$dynamicAnchor" && c.draft == draftV1 {
		if !anchorName(name, c.draft.version) {
			return k.invalid("expected a name that starts with a letter or underscore")
		}
		uri := c.baseString() + "#" + name
		if _, ok := c.dynamic[uri]; ok {
			return k.invalid("duplicate dynamic anchor in the same resource")
		}
		c.dynamic[uri] = s.path
		return nil
	}
	uri, err := c.anchor(name, s.path, k.path)
	if err != nil {
		return err
	}
	if k.name == "$dynamicAnchor" {
		c.dynamic[uri] = s.path
	}
	return nil
}
