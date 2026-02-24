// package main

// import "fmt"

// func main(){


// 	a := 1
// 	for a <= 5{
// 		fmt.Println(a)
// 		a++
// 	}
// 	 for b := range 3 {
//         fmt.Println("range", b)
//     }
// 	for c :=1; c <= 10; c++{
// 		fmt.Println(c)
// 	}

// 	for i :=1; i <= 10; i++{
// 		fmt.Println("From i =" ,i)
// 	}

// }


package main

import "fmt"

func main() {

	a := 1
	for a <= 5 {                       // while-style loop (Go has no while keyword)
		fmt.Println(a)
		a++                             // increment
	}

	for b := range 7{
		fmt.Println("using range =",b)   //using range prints from 0 to 6 
	}

	for c := 1; c <= 10; c++ {         // classic for loop
		fmt.Println(c)
	}

	for i := 1; i <= 10; i++ {         // same loop with label text
		fmt.Println("From i =", i)
	}
}

	
		