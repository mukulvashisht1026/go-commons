// Example demonstrates a local library helper; no services are contacted.
package main

import (
	"fmt"
	commons "github.com/mukulvashisht1026/go-commons"
)

func main() {
	fmt.Println(commons.UniqueStrings([]string{"alpha", "beta", "alpha"}))
}
