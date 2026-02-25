// package main

// import (
// 	"fmt"
// 	"time"
// )

// func main(){

// 	i:= 2
// 	fmt.Print("write ", i , " as ")
// 	switch i {
// 	case 1 :
// 		fmt.Printf("one")
// 	case 2 :
// 		fmt.Println("two")	
// 	case 3 :
// 		fmt.Printf("three")
// 	default:
// 		fmt.Println("something else")
// 	}	
// {
// 	switch time.Now().Weekday()	{
// 		case time.Saturday, time.Sunday:
// 			fmt.Println("weekend days")
// 		default:
// 			fmt.Println("working days")
// 	}

// 	}
// {
// 	t:= time.Now()
// 	switch {
// 	case t.Hour() < 12:
// 		fmt.Println("morning")
// 	case t.Hour() < 18 :
// 		fmt.Println("afternoon")
// 	default:
// 		fmt.Println("evening")		
		
// 	}
// }
// }

package main                               // executable program package

import (
	"fmt"                                   // printing output
	"time"                                  // working with date and time
)

func main() {

	i := 2                                   // integer variable
	fmt.Print("write ", i, " as ")           // prints text without newline

	switch i {                               // switch checks value of i
	case 1:
		fmt.Printf("one")                    // runs if i == 1
	case 2:
		fmt.Println("two")                   // runs if i == 2
	case 3:
		fmt.Printf("three")                  // runs if i == 3
	default:
		fmt.Println("something else")        // runs if no case matches
	}
	// MISTAKE 1 you made earlier:
	// You placed the next switch INSIDE the default block.
	// When i = 2, switch already matched case 2 → default never ran → weekday not printed.
	// Always close the first switch before starting another switch.

	// NOTE: The extra { } block below is not required. It only creates a new scope.
	{
		switch time.Now().Weekday() {        // gets current weekday
		case time.Saturday, time.Sunday:     // multiple values in one case
			fmt.Println("weekend days")
		default:
			fmt.Println("working days")
		}
	}

	// second logic based on current hour
	{
		t := time.Now()                      // current date & time (time.Time struct)

		switch {                             // switch without condition → acts like if-else chain
		case t.Hour() < 12:
			fmt.Println("morning")          // before 12 PM

		case t.Hour() < 18:
			fmt.Println("afternoon")        // 12 PM to 5 PM

		default:
			fmt.Println("evening")          // after 6 PM
		}
	}

	// MISTAKE 2 you made earlier:
	// You wrote: t.Hour < 12
	// Hour is a METHOD, not a variable.
	// Correct usage: t.Hour()
	// Without (), Go thinks you are comparing a function with a number → compile error.
}