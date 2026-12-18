package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
)

const maxContentBytes = 65_535 // batas kolom TEXT di MySQL

// fieldErrors berisi alasan penolakan untuk tiap kolom.
type fieldErrors map[string][]string

var errNotJSONObject = errors.New("body harus berupa objek JSON yang valid")

// parseArticle membaca dan memvalidasi body request. Error dikembalikan hanya kalau
// body-nya tidak bisa dibaca; isi yang tidak memenuhi aturan ada di fieldErrors.
func parseArticle(body []byte) (Article, fieldErrors, error) {
	var a Article
	if err := json.Unmarshal(body, &a); err != nil {
		var wrongType *json.UnmarshalTypeError
		if errors.As(err, &wrongType) && wrongType.Field != "" {
			return a, fieldErrors{wrongType.Field: {"Harus berupa teks."}}, nil
		}
		return a, nil, errNotJSONObject
	}

	// Dirapikan sebelum validasi, supaya spasi saja tidak dihitung sebagai isi.
	a.Title = strings.TrimSpace(a.Title)
	a.Content = strings.TrimSpace(a.Content)
	a.Category = strings.TrimSpace(a.Category)

	problems := fieldErrors{}
	if err := binding.Validator.ValidateStruct(a); err != nil {
		var invalid validator.ValidationErrors
		if !errors.As(err, &invalid) {
			return a, nil, err
		}
		for _, e := range invalid {
			problems[strings.ToLower(e.Field())] = []string{explain(e)}
		}
	}
	if len(a.Content) > maxContentBytes {
		problems["content"] = []string{"Isi terlalu panjang."}
	}
	return a, problems, nil
}

func explain(e validator.FieldError) string {
	switch e.Tag() {
	case "required":
		return "Wajib diisi."
	case "min":
		length := len([]rune(e.Value().(string)))
		return fmt.Sprintf("Minimal %s karakter, sekarang baru %d.", e.Param(), length)
	case "max":
		return fmt.Sprintf("Maksimal %s karakter.", e.Param())
	default: // oneof
		return "Pilih salah satu: " + strings.ReplaceAll(e.Param(), " ", ", ") + "."
	}
}
