package helper

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"math"
	"strconv"
	"strings"
	"time"
)

func DaysBetween(
	start time.Time,
	end time.Time,
) int {
	diffHours := end.Sub(start).Hours()
	days := diffHours / 24

	if days < 0 {
		days = -days
	}

	return int(math.Ceil(days))
}

func DaysIn(month time.Month, year int) int {
	return time.Date(year, month+1, 0, 0, 0, 0, 0, time.UTC).Day()
}

func GenerateToken(timestamp string, salt string) string {
	h := hmac.New(sha256.New, []byte(salt))
	h.Write([]byte(timestamp))

	return hex.EncodeToString(h.Sum(nil))
}

func VerifyToken(timestampStr string, token string, salt string) error {
	// parse timestamp
	timestampInt, err := strconv.ParseInt(timestampStr, 10, 64)
	if err != nil {
		return err
	}
	timestamp := time.Unix(timestampInt, 0)

	if time.Now().After(timestamp) {
		return errors.New("token expired")
	}

	h := hmac.New(sha256.New, []byte(salt))
	h.Write([]byte(timestampStr))
	expected := h.Sum(nil)

	token = strings.TrimSpace(token)
	tokenBytes, err := hex.DecodeString(token)
	if err != nil {
		return errors.New("invalid token")
	}

	valid := hmac.Equal(tokenBytes, expected)

	if !valid {
		return errors.New("invalid token")
	}

	return nil
}
