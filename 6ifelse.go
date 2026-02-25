// package main

// import "fmt"

// func main() {

// 	if 7%2 ==0{
// 		fmt.Println("7 is even")
// 	}else {
// 		fmt.Println("7 is odd")
// 	}

// 	if 8%4 ==0{
// 		fmt.Println("8 is divisible by 4")
// 	}

// 	if 8%2 ==0 || 8%3 ==0{
// 		fmt.Println("8 is divisible by 2 or 3")
// 	}

// 	if 8%2 ==0 && 8%3 ==0{
// 		fmt.Println("8 is divisible by 2 and 3")
// 	}

// 	num := 9
// 	if num < 0 {
// 		fmt.Printf("%d is negitive number",num)
// 	}else if num < 10 {
// 		fmt.Printf("%d number is single digit",num)
// 	}else {
// 		fmt.Printf("%d number is multi digit",num)
// 	}

// }

package main                                // main package (entry point)

import "fmt"                                // fmt for printing output

func main() {

	// IMPORTANT: In Go always write if-else like this:
	// if condition {
	//     ...
	// } else {
	//     ...
	// }
	// ❌ Never put `else` on the next line after `}` (Go auto-inserts semicolon)

	if 7%2 == 0 {                              // checks if 7 is divisible by 2
		fmt.Println("7 is even")                // runs if condition is true
	} else {                                   // must be on same line as }
		fmt.Println("7 is odd")                 // runs if condition is false
	}

	if 8%4 == 0 {                               // simple if (no else needed)
		fmt.Println("8 is divisible by 4")
	}

	if 8%2 == 0 || 8%3 == 0 {                   // OR condition (||) → either true
		fmt.Println("8 is divisible by 2 or 3")
	}

	if 8%2 == 0 && 8%3 == 0 {                   // AND condition (&&) → both must be true
		fmt.Println("8 is divisible by 2 and 3")
	}

	num := 9                                    // variable declaration

	if num < 0 {                                 // first condition check
		fmt.Printf("%d is negative number\n", num)
	} else if num < 10 {                         // else-if chain (checked only if above fails)
		fmt.Printf("%d number is single digit\n", num)
	} else {                                     // final fallback block
		fmt.Printf("%d number is multi digit\n", num)
	}

}