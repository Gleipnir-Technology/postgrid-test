package main

import (
	"bytes"
	"io"
	"os"

	"github.com/rs/zerolog/log"
)

func debugSaveResponse(b []byte) {
	tmpFile, err := os.CreateTemp("/tmp", "request-*.data")
	if err != nil {
		log.Error().Err(err).Msg("failed to create temp file for debugSaveResponse")
		return
	}
	defer tmpFile.Close()

	_, err = io.Copy(tmpFile, bytes.NewReader(b))
	if err != nil {
		log.Error().Err(err).Msg("failed to copy request body in debugSaveRequest")
		return
	}
	log.Info().Str("filename", tmpFile.Name()).Msg("Saved request body")
}
