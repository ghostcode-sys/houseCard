package jsonio

import (
	"encoding/json"
	"io"
)

type jsonIO struct {
	decoder *json.Decoder
	out     io.Writer
}

func (j *jsonIO) DisplayState(state GameStateJSON) error {
	data, err := json.Marshal(state)
	if err != nil {
		return err
	}
	_, err = j.out.Write(append(data, '\n'))
	return err
}

func (j *jsonIO) ReadAction() (ActionJSON, error) {
	var action ActionJSON
	if err := j.decoder.Decode(&action); err != nil {
		return ActionJSON{}, err
	}
	return action, nil
}
