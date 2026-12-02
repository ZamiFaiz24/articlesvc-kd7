package handler

import (
    "encoding/base64"
    "encoding/json"
	"errors"
    "time"
)

type cursorData struct {
    CreatedAt time.Time `json:"created_at"`
    ID        string    `json:"id"`
}

func encodeCursor(data cursorData) (string, error) {
    payload, err := json.Marshal(data)
    if err != nil {
        return "", err
    }

    return base64.RawURLEncoding.EncodeToString(payload), nil
}

func decodeCursor(token string) (cursorData, error) {
    var data cursorData

    payload, err := base64.RawURLEncoding.DecodeString(token)
    if err != nil {
        return data, err
    }

    if err := json.Unmarshal(payload, &data); err != nil {
        return data, err
    }

    if data.ID == "" || data.CreatedAt.IsZero() {
        return data, errors.New("invalid cursor data")
    }

    return data, nil
}