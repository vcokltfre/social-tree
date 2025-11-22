package id

import "time"

const epoch = 1735689600000

var inc uint8

func Next() uint64 {
	inc++
	return uint64((uint64(time.Now().UnixMilli()-epoch) << 8) | uint64(inc))
}
