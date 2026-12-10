package env_test

import (
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/nasermirzaei89/env"
)

type emptyCase struct {
	name         string
	lookup       func(key string) error
	getIsDefault func(key string) bool
	mustGet      func(key string)
}

func valueCase[T comparable](
	name string,
	def T,
	lookup func(key string) (T, error),
	get func(key string, def T) T,
	mustGet func(key string) T,
) emptyCase {
	return emptyCase{
		name: name,
		lookup: func(key string) error {
			_, err := lookup(key)

			return err
		},
		getIsDefault: func(key string) bool { return get(key, def) == def },
		mustGet:      func(key string) { mustGet(key) },
	}
}

func sliceCase[T comparable](
	name string,
	def []T,
	lookup func(key string) ([]T, error),
	get func(key string, def []T) []T,
	mustGet func(key string) []T,
) emptyCase {
	return emptyCase{
		name: name,
		lookup: func(key string) error {
			_, err := lookup(key)

			return err
		},
		getIsDefault: func(key string) bool { return slices.Equal(get(key, def), def) },
		mustGet:      func(key string) { mustGet(key) },
	}
}

func emptyCases() []emptyCase {
	return []emptyCase{
		valueCase("Bool", true, env.LookupBool, env.GetBool, env.MustGetBool),
		valueCase("Duration", 5*time.Second, env.LookupDuration, env.GetDuration, env.MustGetDuration),
		valueCase("Float32", float32(1.5), env.LookupFloat32, env.GetFloat32, env.MustGetFloat32),
		valueCase("Float64", 1.5, env.LookupFloat64, env.GetFloat64, env.MustGetFloat64),
		valueCase("Int", 7, env.LookupInt, env.GetInt, env.MustGetInt),
		valueCase("Int8", int8(7), env.LookupInt8, env.GetInt8, env.MustGetInt8),
		valueCase("Int16", int16(7), env.LookupInt16, env.GetInt16, env.MustGetInt16),
		valueCase("Int32", int32(7), env.LookupInt32, env.GetInt32, env.MustGetInt32),
		valueCase("Int64", int64(7), env.LookupInt64, env.GetInt64, env.MustGetInt64),
		valueCase("String", "def", env.LookupString, env.GetString, env.MustGetString),
		valueCase("Uint", uint(7), env.LookupUint, env.GetUint, env.MustGetUint),
		valueCase("Uint8", uint8(7), env.LookupUint8, env.GetUint8, env.MustGetUint8),
		valueCase("Uint16", uint16(7), env.LookupUint16, env.GetUint16, env.MustGetUint16),
		valueCase("Uint32", uint32(7), env.LookupUint32, env.GetUint32, env.MustGetUint32),
		valueCase("Uint64", uint64(7), env.LookupUint64, env.GetUint64, env.MustGetUint64),

		sliceCase("Float32Slice", []float32{1.5}, env.LookupFloat32Slice, env.GetFloat32Slice, env.MustGetFloat32Slice),
		sliceCase("Float64Slice", []float64{1.5}, env.LookupFloat64Slice, env.GetFloat64Slice, env.MustGetFloat64Slice),
		sliceCase("IntSlice", []int{7}, env.LookupIntSlice, env.GetIntSlice, env.MustGetIntSlice),
		sliceCase("Int8Slice", []int8{7}, env.LookupInt8Slice, env.GetInt8Slice, env.MustGetInt8Slice),
		sliceCase("Int16Slice", []int16{7}, env.LookupInt16Slice, env.GetInt16Slice, env.MustGetInt16Slice),
		sliceCase("Int32Slice", []int32{7}, env.LookupInt32Slice, env.GetInt32Slice, env.MustGetInt32Slice),
		sliceCase("Int64Slice", []int64{7}, env.LookupInt64Slice, env.GetInt64Slice, env.MustGetInt64Slice),
		sliceCase("StringSlice", []string{"def"}, env.LookupStringSlice, env.GetStringSlice, env.MustGetStringSlice),
		sliceCase("UintSlice", []uint{7}, env.LookupUintSlice, env.GetUintSlice, env.MustGetUintSlice),
		sliceCase("Uint8Slice", []uint8{7}, env.LookupUint8Slice, env.GetUint8Slice, env.MustGetUint8Slice),
		sliceCase("Uint16Slice", []uint16{7}, env.LookupUint16Slice, env.GetUint16Slice, env.MustGetUint16Slice),
		sliceCase("Uint32Slice", []uint32{7}, env.LookupUint32Slice, env.GetUint32Slice, env.MustGetUint32Slice),
		sliceCase("Uint64Slice", []uint64{7}, env.LookupUint64Slice, env.GetUint64Slice, env.MustGetUint64Slice),

		valueCase("GenericBool", true, env.Lookup[bool], env.Get[bool], env.MustGet[bool]),
		valueCase("GenericDuration", 5*time.Second, env.Lookup[time.Duration], env.Get[time.Duration],
			env.MustGet[time.Duration]),
		valueCase("GenericFloat32", float32(1.5), env.Lookup[float32], env.Get[float32], env.MustGet[float32]),
		valueCase("GenericFloat64", 1.5, env.Lookup[float64], env.Get[float64], env.MustGet[float64]),
		valueCase("GenericInt", 7, env.Lookup[int], env.Get[int], env.MustGet[int]),
		valueCase("GenericInt8", int8(7), env.Lookup[int8], env.Get[int8], env.MustGet[int8]),
		valueCase("GenericInt16", int16(7), env.Lookup[int16], env.Get[int16], env.MustGet[int16]),
		valueCase("GenericInt32", int32(7), env.Lookup[int32], env.Get[int32], env.MustGet[int32]),
		valueCase("GenericInt64", int64(7), env.Lookup[int64], env.Get[int64], env.MustGet[int64]),
		valueCase("GenericString", "def", env.Lookup[string], env.Get[string], env.MustGet[string]),
		valueCase("GenericUint", uint(7), env.Lookup[uint], env.Get[uint], env.MustGet[uint]),
		valueCase("GenericUint8", uint8(7), env.Lookup[uint8], env.Get[uint8], env.MustGet[uint8]),
		valueCase("GenericUint16", uint16(7), env.Lookup[uint16], env.Get[uint16], env.MustGet[uint16]),
		valueCase("GenericUint32", uint32(7), env.Lookup[uint32], env.Get[uint32], env.MustGet[uint32]),
		valueCase("GenericUint64", uint64(7), env.Lookup[uint64], env.Get[uint64], env.MustGet[uint64]),

		sliceCase("GenericFloat32Slice", []float32{1.5}, env.Lookup[[]float32], env.Get[[]float32],
			env.MustGet[[]float32]),
		sliceCase("GenericFloat64Slice", []float64{1.5}, env.Lookup[[]float64], env.Get[[]float64],
			env.MustGet[[]float64]),
		sliceCase("GenericIntSlice", []int{7}, env.Lookup[[]int], env.Get[[]int], env.MustGet[[]int]),
		sliceCase("GenericInt8Slice", []int8{7}, env.Lookup[[]int8], env.Get[[]int8], env.MustGet[[]int8]),
		sliceCase("GenericInt16Slice", []int16{7}, env.Lookup[[]int16], env.Get[[]int16], env.MustGet[[]int16]),
		sliceCase("GenericInt32Slice", []int32{7}, env.Lookup[[]int32], env.Get[[]int32], env.MustGet[[]int32]),
		sliceCase("GenericInt64Slice", []int64{7}, env.Lookup[[]int64], env.Get[[]int64], env.MustGet[[]int64]),
		sliceCase("GenericStringSlice", []string{"def"}, env.Lookup[[]string], env.Get[[]string],
			env.MustGet[[]string]),
		sliceCase("GenericUintSlice", []uint{7}, env.Lookup[[]uint], env.Get[[]uint], env.MustGet[[]uint]),
		sliceCase("GenericUint8Slice", []uint8{7}, env.Lookup[[]uint8], env.Get[[]uint8], env.MustGet[[]uint8]),
		sliceCase("GenericUint16Slice", []uint16{7}, env.Lookup[[]uint16], env.Get[[]uint16], env.MustGet[[]uint16]),
		sliceCase("GenericUint32Slice", []uint32{7}, env.Lookup[[]uint32], env.Get[[]uint32], env.MustGet[[]uint32]),
		sliceCase("GenericUint64Slice", []uint64{7}, env.Lookup[[]uint64], env.Get[[]uint64], env.MustGet[[]uint64]),
	}
}

func TestEmptyValueIsNotSet(t *testing.T) {
	for _, tc := range emptyCases() {
		t.Run("Lookup"+tc.name, func(t *testing.T) {
			t.Setenv("V1", "")

			err := tc.lookup("V1")

			var notSetErr env.NotSetError
			assertTrue(t, errors.As(err, &notSetErr))
			assertEqual(t, "V1", notSetErr.Key)
		})

		t.Run("Get"+tc.name+"WithDefault", func(t *testing.T) {
			t.Setenv("V1", "")

			assertTrue(t, tc.getIsDefault("V1"))
		})

		t.Run("MustGet"+tc.name, func(t *testing.T) {
			t.Setenv("V1", "")

			funcDidPanic, message := didPanic(func() { tc.mustGet("V1") })
			assertTrue(t, funcDidPanic)

			err, ok := message.(error)
			assertTrue(t, ok)

			var notSetErr env.NotSetError
			assertTrue(t, errors.As(err, &notSetErr))
		})
	}
}
