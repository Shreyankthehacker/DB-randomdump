package main

import (
	"fmt"
)

// Define a struct
type MyMarshaler struct {
	value int
}

func (m *MyMarshaler) MarshalBinary()([]byte,error){
	return []byte(fmt.Sprintf("The binary value encoded is %d", m.value)),nil
}


func main() {
	m := &MyMarshaler{value: 10}
	binaryVal, err := m.MarshalBinary()
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Printf("Binary value: %v\n", binaryVal)     
	fmt.Printf("As string: %s\n", binaryVal)       
}
