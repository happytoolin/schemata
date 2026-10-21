package gen

import "fmt"

func omissionRule(name string) bool {
	return name == "omitempty" || name == "omitzero" || name == "omitnil"
}

func omissionCondition(rule, kind, expr, pointer string) (string, error) {
	if pointer != "" && rule != "omitzero" {
		return pointer + " != nil", nil
	}
	if kind == "slice" || kind == "map" {
		if rule == "omitzero" {
			return "len(" + expr + ") > 0", nil
		}
		return expr + " != nil", nil
	}
	if kind == "pointer" {
		if rule == "omitzero" {
			return "", fmt.Errorf("omitzero is not supported on struct pointers")
		}
		return expr + " != nil", nil
	}
	if rule == "omitnil" {
		return "", nil
	}
	condition := ""
	switch kind {
	case "string":
		condition = expr + ` != ""`
	case "bool":
		condition = expr
	case "int", "int64", "uint64", "time.Duration", "float64":
		condition = expr + " != 0"
	case "time.Time":
		condition = expr + " != (time.Time{})"
	default:
		return "", fmt.Errorf("%s is not supported on value structs", rule)
	}
	if pointer != "" {
		condition = pointer + " != nil && " + condition
	}
	return condition, nil
}
