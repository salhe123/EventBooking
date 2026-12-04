package qrcode

import qr "github.com/skip2/go-qrcode"

func PNG(content string) ([]byte, error) {
	return qr.Encode(content, qr.Medium, 256)
}
