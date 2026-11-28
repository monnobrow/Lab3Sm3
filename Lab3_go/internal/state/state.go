package state

import (
	"bytes"
	"encoding/gob"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

const binaryMagic = "LR3G\x01"

func Read(filename string, kind byte, target any) error {
	data, err := os.ReadFile(filename)
	if err != nil {
		return err
	}
	// JSON is still accepted when a legacy file has a .bin extension.
	if !bytes.HasPrefix(data, []byte(binaryMagic)) {
		return json.Unmarshal(data, target)
	}
	payload := data[len(binaryMagic):]
	if len(payload) == 0 || payload[0] != kind {
		return errors.New("неверная метка структуры в двоичном файле")
	}
	reader := bytes.NewReader(payload[1:])
	if err := gob.NewDecoder(reader).Decode(target); err != nil {
		return fmt.Errorf("повреждён двоичный файл: %w", err)
	}
	if reader.Len() != 0 {
		return errors.New("лишние данные в двоичном файле")
	}
	return nil
}

func Write(filename string, kind byte, value any) error {
	temp, err := os.CreateTemp(filepath.Dir(filename), ".lab3-*")
	if err != nil {
		return err
	}
	defer os.Remove(temp.Name())
	var writeErr error
	if filepath.Ext(filename) == ".bin" {
		if _, writeErr = temp.WriteString(binaryMagic + string(kind)); writeErr == nil {
			writeErr = gob.NewEncoder(temp).Encode(value)
		}
	} else {
		writeErr = json.NewEncoder(temp).Encode(value)
	}
	closeErr := temp.Close()
	if writeErr != nil {
		return writeErr
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(temp.Name(), filename)
}
