package printer

import "testing"

type Test struct {
	input  []byte
	output int
	err    error
}

var tests = []Test{
	{[]byte("Hello, World!"), 13, nil},
	{[]byte("Прив, мир!"), 10, nil},
	{[]byte{0xff, 0xfe, 0xfd}, 0, ErrInvalidUTF8},
}

func TestGetUTFLength(t *testing.T) {
	for _, test := range tests {
		numBytes, curErr := GetUTFLength(test.input)
		if numBytes != test.output || curErr != test.err {
			t.Fatalf("GetUTFLength(%v) = %d, want %d, error: %v", test.input, numBytes, test.output, curErr)
		}
	}
}

// func TestPrintHello(t *testing.T) {
// 	got := PrintHello("Igor")
// 	expected := "Hello, Igor!"

// 	if got != expected {
// 		t.Fatalf(`PrintHello("Igor") = %q, want %q`, got, expected)
// 	}

// 	for name := range names {
// 		if name != "Igor" {
// 			t.Fatalf(`got %q, want %q`, name, "Igor")
// 		} else {
// 			break
// 		}
// 	}
// }

// func TestPrintHelloIvan(t *testing.T) {
// 	got := PrintHello("Ivan")
// 	expected := "Hello, Ivan!"

// 	if got != expected {
// 		t.Fatalf(`PrintHello("Ivan") = %q, want %q`, got, expected)
// 	}
// }

// func TestCheckAdult(t *testing.T) {

// 	got := CheckAdult(16)
// 	expected := false

// 	if got != expected {
// 		t.Fatalf(`CheckAdult(20) = %t, want %t`, got, expected)
// 	}
// }
