package main

import (
	"fmt"
)

type TLVMarshaler[T any ] struct {
	value T 
	valueMarshaler *ValueMarshaler[T]
}


func (m *TLVMarshaler[T]) MarshalBinary() ([]byte , error){
	buf:=bytes.Buffer{}

	
}