package iojson

import (
	"io"

	stringsrunes "github.com/suggejimood/go-learning-journey/05-strings-runes"
)

func ParseEnvReader(r io.Reader) (map[string]string, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}

	return stringsrunes.ParseEnv(string(data))
}
