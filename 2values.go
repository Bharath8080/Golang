// package main                          // entry package, program starts here
// import "fmt"                          // imports formatting/printing package

// func main(){                          // main function = execution starts
// 	fmt.Println("1+1=",1+1)            // prints integer addition
// 	fmt.Println("7%3=", 7%3)           // prints modulus (remainder)
// 	fmt.Println("go" + "lang")         // string concatenation
// }

package main                              // main package required for executable

import "fmt"                              // fmt provides print functions

func main() {                             // program entry point

	fmt.Printf("1+1 = %d\n", 1+1)         // %d → integer formatting
	fmt.Printf("7%%3 = %d\n", 7%3)        // %% prints % symbol, %d prints remainder
	fmt.Printf("%s\n", "go"+"lang")       // %s → string formatting

	// fmt.Printf("value: %v, type: %T\n", 1+1, 1+1)         // %v value, %T datatype (int)
	// fmt.Printf("value: %v, type: %T\n", "golang", "golang") // string value + type

	// fmt.Printf("value: %v, type: %T\n", true, true)       // boolean value and type
	// fmt.Printf("value: %v, type: %T\n", 1.23, 1.23)       // float value and type

	// msg := fmt.Sprintf("Result = %d", 1+1)  // Sprintf returns formatted string
	// fmt.Println(msg)                        // prints stored string
}