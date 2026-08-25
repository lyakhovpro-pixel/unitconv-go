package unitconv_test

import (
	"fmt"
	"log"

	unitconv "github.com/lyakhovpro-pixel/unitconv-go"
)

func ExampleConvert() {
	value, err := unitconv.Convert(2.5, "mi", "km")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%.6f km\n", value)
	// Output: 4.023360 km
}

func ExampleConvert_temperature() {
	value, err := unitconv.Convert(68, "F", "C")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%.1f C\n", value)
	// Output: 20.0 C
}
