package bgpcommunity

import (
	"encoding/binary"
	"fmt"
	"strconv"
	"strings"
)

type Standard []byte

func (std *Standard) Bytes() []byte {
	out := make([]byte, 4)
	copy(out, *std)
	return out
}

func (std *Standard) String() string {
	return fmt.Sprintf("%s:%s", std.stringSlice(0, 2), std.stringSlice(2, 4))
}

func (std *Standard) ASN() []byte {
	return std.slice(0, 2)
}

func (std *Standard) ASNString() string {
	return std.stringSlice(0, 2)
}

func (std *Standard) Final() []byte {
	return std.slice(2, 4)
}

func (std *Standard) FinalString() string {
	return std.stringSlice(2, 4)
}

func (std *Standard) slice(start, end int) []byte {
	out := make([]byte, 4)
	copy(out, std.Bytes()[start:end])
	return out
}

func (std *Standard) stringSlice(start, end int) string {
	b := std.slice(start, end)
	return fmt.Sprint(binary.BigEndian.Uint16(b))
}

func (std *Standard) Equal(other []byte) bool {
	b := std.Bytes()
	for i := range b {
		if b[i] != other[i] {
			return false
		}
	}
	return true
}

func (std *Standard) IsReserved() bool {
	for _, res := range reserved {
		if std.Equal(res) {
			return true
		}
	}
	return false
}

func (std *Standard) MarshalJSON() ([]byte, error) {
	return []byte(fmt.Sprintf(`"%s"`, std.String())), nil
}

func (std *Standard) UnmarshalJSON(b []byte) error {
	parsed, err := ParseStandard(string(b))
	if err != nil {
		return err
	}
	*std = parsed
	return nil
}

func ParseStandard(value string) (Standard, error) {
	value = strings.Trim(value, "\"")
	parts := strings.Split(value, ":")
	if len(parts) > 2 {
		return nil, fmt.Errorf("standard community cannot have more than two colon-separated values")
	}
	asBytes := make([]byte, 4)
	for i, part := range parts {
		num, err := strconv.ParseUint(part, 10, 16)
		if err != nil {
			return nil, err
		}
		binary.BigEndian.PutUint16(asBytes[i*2:(i+1)*2], uint16(num))
	}
	return asBytes, nil
}

func MustParseStandard(value string) Standard {
	parsed, err := ParseStandard(value)
	if err != nil {
		panic(err)
	}
	return parsed
}
