package shortener

import (
	"fmt"
	"os"

	"github.com/speps/go-hashids/v2"
)

const base62Chats = "0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"

func NewHashID() (*hashids.HashID, error) {
	salt := os.Getenv("HASHID_SALT")
	if salt == "" {
		salt = "mysecret-key-here"
	}

	hd := hashids.NewData()
	hd.Salt = salt
	hd.Alphabet = base62Chats

	h, err := hashids.NewWithData(hd)
	if err != nil {
		return nil, fmt.Errorf("failed to create hashid: %w", err)
	}

	return h, nil
}

func Encode(h *hashids.HashID, id int) (string, error) {
	return h.Encode([]int{id})
}

func Decode(h *hashids.HashID, hash string) (int, error) {
	ids, err := h.DecodeWithError(hash)
	if err != nil {
		return 0, fmt.Errorf("failed to decode hash: %w", err)
	}

	if len(ids) == 0 {
		return 0, fmt.Errorf("no id found in hash")
	}

	return ids[0], nil
}
