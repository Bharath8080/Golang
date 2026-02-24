// package main

// import (
// 	"fmt"
// 	"math"
// )
// func main(){
// 	const a = 25
// 	fmt.Println(a)
// 	fmt.Println(math.Sqrt(a))

// 	const b = "KL Rahul"
// 	fmt.Println(b)
// 	fmt.Println(len(b))
	
// }

package main                               // main package for executable program

import (
	"fmt"                                  // fmt for printing
	"math"                                 // math package for mathematical functions
)

func main() {                              // program entry point

	const a = 25                            // constant integer (cannot be changed)
	fmt.Println(a)                          // prints constant value
	fmt.Println(math.Sqrt(a))               // math.Sqrt returns square root (float64)

	const b = "KL Rahul"                    // constant string
	fmt.Println(b)                          // prints string value
	fmt.Println(len(b))                     // len() returns length of string (bytes)
}