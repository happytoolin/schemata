package velo

import "github.com/happytoolin/velo/internal/imagetype"

// FileImageType reads the first 4096 bytes of the file at path and returns
// their ImageType. It returns empty text when os.Stat fails, when path names
// a directory, or when the file cannot be opened or read.
func FileImageType(path string) string { return imagetype.File(path) }

// Image reports whether the file at path holds one of the image types that
// go-playground's image rule accepts: BMP, GIF, JPEG, JPEG 2000 (jp2, jpx,
// jpm), PNG, SVG, TIFF, WebP, ICO, PBM, PGM, PPM, or XPM. Animated PNG and
// the other types that ImageType names fail.
func Image(path string) bool {
	switch FileImageType(path) {
	case "image/bmp", "image/gif", "image/jpeg", "image/jp2", "image/jpx", "image/jpm", "image/png",
		"image/svg+xml", "image/tiff", "image/webp", "image/x-icon", "image/x-portable-bitmap",
		"image/x-portable-graymap", "image/x-portable-pixmap", "image/x-xpixmap":
		return true
	}
	return false
}

// ImageType returns the image MIME type, such as "image/png", that mimetype
// v1.4.15 detects in the first 4096 bytes of data. It returns empty text when
// mimetype detects a type that is not an image.
func ImageType(data []byte) string { return imagetype.Detect(data) }
