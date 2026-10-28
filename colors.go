package velo

// The checks in this file use the regular expressions of
// go-playground/validator v10.30.5.

// HexColor accepts # and 3, 4, 6, or 8 hexadecimal digits.
func HexColor(s string) bool { return hexColorRegex().MatchString(s) }

// RGB accepts rgb() with three numbers from 0 to 255, or three percentages
// from 0% to 255%. Spaces are allowed around the values.
func RGB(s string) bool { return rgbRegex().MatchString(s) }

// RGBA accepts rgba() with the RGB channels and an alpha value. As in
// go-playground, the alpha value is 0, 1, or 0 followed by any one character
// and digits from 1 to 9, so "0.5" and "0x5" both pass.
func RGBA(s string) bool { return rgbaRegex().MatchString(s) }

// HSL accepts hsl() with a hue from 0 to 360 and two percentages from 0% to
// 100%. Spaces are allowed around the values.
func HSL(s string) bool { return hslRegex().MatchString(s) }

// HSLA accepts hsla() with the HSL channels and the alpha value that RGBA
// accepts.
func HSLA(s string) bool { return hslaRegex().MatchString(s) }

// CMYK accepts cmyk() with four percentages from 0% to 100%. Spaces are
// allowed only around the commas.
func CMYK(s string) bool { return cmykRegex().MatchString(s) }

// Color accepts a value that HexColor, RGB, RGBA, HSL, HSLA, or CMYK accepts,
// as the go-playground alias iscolor does.
func Color(s string) bool { return HexColor(s) || RGB(s) || RGBA(s) || HSL(s) || HSLA(s) || CMYK(s) }
