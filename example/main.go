// Command example demonstrates the iso4217 packages.
package main

import (
	"fmt"

	"iso4217/internal/amount"
	"iso4217/internal/codes"
	"iso4217/internal/format"
)

func main() {
	fmt.Println("USD valid:", codes.IsValid("USD"))
	fmt.Println("JPY decimals:", func() int {
		c, _ := codes.Lookup("JPY")
		return c.Decimals
	}())

	a, err := amount.FromFloat(123.45, "USD")
	if err != nil {
		panic(err)
	}
	fmt.Println("format:", format.Format(a))

	b, _ := amount.FromFloat(10.00, "USD")
	sum, err := amount.Add(a, b)
	if err != nil {
		panic(err)
	}
	fmt.Println("add:", format.Format(sum))
}
