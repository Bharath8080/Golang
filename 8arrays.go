// package main

// import "fmt"

// func main(){

// 	var a [5]int
// 	fmt.Println("empty array :", a)

// 	a[4]=10
// 	fmt.Println("array :", a)
// 	fmt.Println("value at 4th position :",a[4])
// 	fmt.Println("length of array :",len(a))

// 	b:= [5]int{1,2,3,4,5}
// 	fmt.Println("declared array :",b)

// 	for i:=0;i<len(b);i++{
// 		fmt.Println("value at",i,"position :",b[i])
// 	}

// 	for i,v:=range b{
// 		fmt.Println("value at",i,"position :",v)
// 	}

// 	c:= [2][2]int{{1,2},{3,4}}
// 	fmt.Println("2d array :",c)

// 	d:= [...]int{1,2,3,4,5}
// 	fmt.Println("array :",d)
// 	fmt.Println("length of array :",len(d))

// 	e:= [...]int{100,3:400,500}
// 	fmt.Println("index value array :",e)

// 	f:=[...]string{"hello","world","go","lang"}
// 	fmt.Println("string array :",f)

// 	g:=[][]int{{1,2,3,4},{5,6,7,8}}
// 	fmt.Println("2d array :",g)
// }


package main                               // executable program

import "fmt"                               // for printing

func main() {

	var a [5]int                             // declares array of size 5 (default values = 0)
	fmt.Println("empty array :", a)          // prints [0 0 0 0 0]

	a[4] = 10                                // assign value at index 4 (5th position)
	fmt.Println("array :", a)
	fmt.Println("value at 4th position :", a[4]) // access element by index
	fmt.Println("length of array :", len(a))     // len() returns array size

	b := [5]int{1, 2, 3, 4, 5}                // declare & initialize array
	fmt.Println("declared array :", b)

	for i := 0; i < len(b); i++ {             // classic for loop
		fmt.Println("value at", i, "position :", b[i])
	}

	for i, v := range b {                     // range loop (index + value)
		fmt.Println("value at", i, "position :", v)
	}

	c := [2][2]int{{1, 2}, {3, 4}}            // 2D fixed-size array
	fmt.Println("2d array :", c)

	d := [...]int{1, 2, 3, 4, 5}               // compiler auto-counts size
	fmt.Println("array :", d)
	fmt.Println("length of array :", len(d))

	e := [...]int{100, 3: 400, 500}            // indexed initialization (index 3 = 400)
	fmt.Println("index value array :", e)      // missing indices auto-filled with 0

	f := [...]string{"hello", "world", "go", "lang"} // string array
	fmt.Println("string array :", f)

	g := [][]int{{1, 2, 3, 4}, {5, 6, 7, 8}}   // slice of slices (NOT true 2D array)
	fmt.Println("2d array :", g)

}

	
		
