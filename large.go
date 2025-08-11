package bgpcommunity

import (
	"encoding/binary"
	"fmt"
	"strconv"
	"strings"
)

type Large []byte

func (lg *Large) String() string {
	return fmt.Sprintf("%s:%s:%s", lg.stringSlice(0, 4), lg.stringSlice(4, 8), lg.stringSlice(8, 12))
}

func (lg *Large) Bytes() []byte {
	out := make([]byte, 12)
	copy(out, *lg)
	return out
}

func (lg *Large) Equal(other []byte) bool {
	b := lg.Bytes()
	for i := range b {
		if b[i] != other[i] {
			return false
		}
	}
	return true
}

func (lg *Large) slice(start, end int) []byte {
	out := make([]byte, 4)
	copy(out, lg.Bytes()[start:end])
	return out
}

func (lg *Large) stringSlice(start, end int) string {
	b := lg.slice(start, end)
	return fmt.Sprint(binary.BigEndian.Uint32(b))
}

func (lg *Large) GlobalAdministrator() []byte {
	return lg.slice(0, 4)
}

func (lg *Large) GlobalAdministratorString() string {
	return lg.stringSlice(0, 4)
}

func (lg *Large) LocalData1() []byte {
	return lg.slice(4, 8)
}

func (lg *Large) LocalData1String() string {
	return lg.stringSlice(4, 8)
}

func (lg *Large) LocalData2() []byte {
	return lg.slice(8, 12)
}

func (lg *Large) LocalData2String() string {
	return lg.stringSlice(8, 12)
}

func (lg *Large) MarshalJSON() ([]byte, error) {
	return []byte(fmt.Sprintf(`"%s"`, lg.String())), nil
}

func (lg *Large) UnmarshalJSON(b []byte) error {
	parsed, err := ParseLarge(string(b))
	if err != nil {
		return err
	}
	*lg = parsed
	return nil
}

func ParseLarge(value string) (Large, error) {
	value = strings.Trim(value, "\"")
	parts := strings.Split(value, ":")
	if len(parts) > 3 {
		return nil, fmt.Errorf("large community cannot have more than three colon-separated values")
	}
	asBytes := make([]byte, 12)
	for i, part := range parts {
		num, err := strconv.ParseUint(part, 10, 32)
		if err != nil {
			return nil, err
		}
		binary.BigEndian.PutUint32(asBytes[i*4:(i+1)*4], uint32(num))
	}
	return asBytes, nil
}

func MustParseLarge(value string) Large {
	parsed, err := ParseLarge(value)
	if err != nil {
		panic(err)
	}
	return parsed
}
