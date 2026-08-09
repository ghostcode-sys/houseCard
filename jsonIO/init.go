package jsonio

import (
	"encoding/json"
	"io"
)

func CreateJSONIO(in io.Reader, out io.Writer) IOInterface {
	return &jsonIO{
		decoder: json.NewDecoder(in),
		out:     out,
	}
}
