// Package codetable finds codes in sorted code tables.
//
// A table is a string of sorted codes of one length, each followed by a
// space, such as "AD AE AF ". The country, currency, subdivision, and BCP 47
// checks keep their codes in such tables.
package codetable

// Contains reports whether code is in table, which holds sorted codes of
// len(code) bytes, each followed by a space.
func Contains(table, code string) bool {
	w := len(code) + 1
	i, j := 0, len(table)/w
	for i < j {
		h := int(uint(i+j) >> 1)
		if table[h*w:h*w+w-1] < code {
			i = h + 1
		} else {
			j = h
		}
	}
	return i < len(table)/w && table[i*w:i*w+w-1] == code
}
