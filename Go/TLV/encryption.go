package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
)

type Int32Marshaler struct {
	value int32
}

func (m *Int32Marshaler) MarshalBinary() ([]byte, error) {
	buf := bytes.Buffer{}
	if err := binary.Write(&buf, binary.LittleEndian, m.value); err != nil {
		return nil, fmt.Errorf("Int32Marshaler.MarshalBinary: %w", err)
	}
	return buf.Bytes(), nil
}

// NumberClass supports both numbers and strings
type NumberClass[T any] struct {
	value T
}

func (m *NumberClass[T]) MarshalLing() ([]byte, error) {
	buf := bytes.Buffer{}

	switch v := any(m.value).(type) {
	case string:
		// Convert string to []byte
		if err := binary.Write(&buf, binary.LittleEndian, []byte(v)); err != nil {
			return nil, fmt.Errorf("ValueMarshaler.MarshalBinary: %w", err)
		}
	case int32, int64, float32, float64:
		// Write numbers directly
		if err := binary.Write(&buf, binary.LittleEndian, v); err != nil {
			return nil, fmt.Errorf("ValueMarshaler.MarshalBinary: %w", err)
		}
	default:
		return nil, fmt.Errorf("unsupported type %T", v)
	}

	return buf.Bytes(), nil
}


func (m *NumberClass[T])UnMarshalling(data []byte) error{
	var value T
	err:= binary.Read(bytes.NewReader(data),binary.LittleEndian,&value);
	if err!=nil{
		return fmt.Errorf("value unmarshaler error %w",err)
	}
	m.value = value
	return nil
}

func main() {
	// Example 1: Marshaling int32
	intMar := &Int32Marshaler{value: 9}
	b, err := intMar.MarshalBinary()
	if err != nil {
		panic(err)
	}
	fmt.Printf("Binary form (raw bytes): %08b\n", b) // shows padded binary
	fmt.Println("As bytes:", b)

	// Example 2: Marshaling string
	strMar := &NumberClass[string]{value: "Shreyank"}
	bytes, err := strMar.MarshalLing()
	if err != nil {
		panic(err)
	}
	fmt.Println("Marshalled string:", bytes)

	// Example 3: Marshaling float64
	floatMar := &NumberClass[float64]{value: 3.14}
	fbytes, err := floatMar.MarshalLing()
	if err != nil {
		panic(err)
	}
	fmt.Println("Marshalled float64:", fbytes)

	err= floatMar.UnMarshalling(bytes)
	if err!=nil{
		panic(err)
	}
	fmt.Println("Unmarshallled value",floatMar.value)
}
