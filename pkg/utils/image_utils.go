package utils

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	_ "image/gif"
	_ "image/png"
	"io"
	"net/http"
	"os"
	"strings"

	"github.com/drama-generator/backend/pkg/httpclient"
)

// ImageToBase64 将图片转换为 base64 编码
// 支持本地文件路径和 HTTP/HTTPS URL
func ImageToBase64(imagePath string) (string, error) {
	var data []byte
	var err error

	if strings.HasPrefix(imagePath, "http://") || strings.HasPrefix(imagePath, "https://") {
		// 从 URL 下载图片
		data, err = downloadImageFromURL(imagePath)
		if err != nil {
			return "", fmt.Errorf("failed to download image from URL: %w", err)
		}
	} else {
		// 从本地文件读取
		data, err = os.ReadFile(imagePath)
		if err != nil {
			return "", fmt.Errorf("failed to read local image file: %w", err)
		}
	}

	// 转换为 base64
	base64Str := base64.StdEncoding.EncodeToString(data)

	// 检测 MIME 类型
	mimeType := detectImageMimeType(data)

	// 返回 data URI 格式
	return fmt.Sprintf("data:%s;base64,%s", mimeType, base64Str), nil
}

// ImageToBase64WithLimit converts an image to a data URI. If the encoded data
// would exceed maxBytes, it downscales and JPEG-compresses the image so API
// requests do not exceed provider storage/request-size limits.
func ImageToBase64WithLimit(imagePath string, maxBytes int) (string, error) {
	data, err := readImageBytes(imagePath)
	if err != nil {
		return "", err
	}

	dataURI := encodeDataURI(data, detectImageMimeType(data))
	if maxBytes <= 0 || len(dataURI) <= maxBytes {
		return dataURI, nil
	}

	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return "", fmt.Errorf("image is too large (%d bytes encoded) and cannot be compressed: %w", len(dataURI), err)
	}

	maxDimension := 1280
	quality := 82
	for attempts := 0; attempts < 8; attempts++ {
		resized := resizeImageToFit(img, maxDimension)
		var buf bytes.Buffer
		if err := jpeg.Encode(&buf, flattenToOpaque(resized), &jpeg.Options{Quality: quality}); err != nil {
			return "", fmt.Errorf("failed to compress image: %w", err)
		}

		compressedURI := encodeDataURI(buf.Bytes(), "image/jpeg")
		if len(compressedURI) <= maxBytes {
			return compressedURI, nil
		}

		if quality > 62 {
			quality -= 8
		} else {
			maxDimension = maxDimension * 3 / 4
			if maxDimension < 512 {
				maxDimension = 512
			}
		}
	}

	return "", fmt.Errorf("image remains too large after compression")
}

func readImageBytes(imagePath string) ([]byte, error) {
	if strings.HasPrefix(imagePath, "http://") || strings.HasPrefix(imagePath, "https://") {
		data, err := downloadImageFromURL(imagePath)
		if err != nil {
			return nil, fmt.Errorf("failed to download image from URL: %w", err)
		}
		return data, nil
	}

	data, err := os.ReadFile(imagePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read local image file: %w", err)
	}
	return data, nil
}

func encodeDataURI(data []byte, mimeType string) string {
	return fmt.Sprintf("data:%s;base64,%s", mimeType, base64.StdEncoding.EncodeToString(data))
}

func resizeImageToFit(src image.Image, maxDimension int) image.Image {
	bounds := src.Bounds()
	width := bounds.Dx()
	height := bounds.Dy()
	if width <= maxDimension && height <= maxDimension {
		return src
	}

	newWidth := width
	newHeight := height
	if width >= height {
		newWidth = maxDimension
		newHeight = max(1, height*maxDimension/width)
	} else {
		newHeight = maxDimension
		newWidth = max(1, width*maxDimension/height)
	}

	dst := image.NewRGBA(image.Rect(0, 0, newWidth, newHeight))
	for y := 0; y < newHeight; y++ {
		srcY := bounds.Min.Y + y*height/newHeight
		for x := 0; x < newWidth; x++ {
			srcX := bounds.Min.X + x*width/newWidth
			dst.Set(x, y, src.At(srcX, srcY))
		}
	}
	return dst
}

func flattenToOpaque(src image.Image) image.Image {
	bounds := src.Bounds()
	dst := image.NewRGBA(bounds)
	draw.Draw(dst, bounds, &image.Uniform{C: color.White}, image.Point{}, draw.Src)
	draw.Draw(dst, bounds, src, bounds.Min, draw.Over)
	return dst
}

// downloadImageFromURL 从 URL 下载图片数据
func downloadImageFromURL(url string) ([]byte, error) {
	resp, err := httpclient.Default().Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP error: %d", resp.StatusCode)
	}

	return io.ReadAll(resp.Body)
}

// detectImageMimeType 检测图片的 MIME 类型
func detectImageMimeType(data []byte) string {
	if len(data) < 12 {
		return "image/jpeg" // 默认
	}

	// PNG: 89 50 4E 47
	if data[0] == 0x89 && data[1] == 0x50 && data[2] == 0x4E && data[3] == 0x47 {
		return "image/png"
	}

	// JPEG: FF D8 FF
	if data[0] == 0xFF && data[1] == 0xD8 && data[2] == 0xFF {
		return "image/jpeg"
	}

	// GIF: 47 49 46
	if data[0] == 0x47 && data[1] == 0x49 && data[2] == 0x46 {
		return "image/gif"
	}

	// WebP: 52 49 46 46 ... 57 45 42 50
	if data[0] == 0x52 && data[1] == 0x49 && data[2] == 0x46 && data[3] == 0x46 &&
		data[8] == 0x57 && data[9] == 0x45 && data[10] == 0x42 && data[11] == 0x50 {
		return "image/webp"
	}

	return "image/jpeg" // 默认
}
