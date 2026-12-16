package iojson

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

type Money int64

func (m Money) String() string {
	sign := ""
	kurus := int64(m)
	if kurus < 0 {
		sign = "-"
		kurus = -kurus
	}

	lira := strconv.FormatInt(kurus/100, 10)

	var b strings.Builder
	for i, r := range lira {
		if i > 0 && (len(lira)-i)%3 == 0 {
			b.WriteByte('.')
		}
		b.WriteRune(r)
	}

	return fmt.Sprintf("%s%s,%02d TL", sign, b.String(), kurus%100)
}

func (m Money) MarshalJSON() ([]byte, error) {
	return json.Marshal(m.String())
}
