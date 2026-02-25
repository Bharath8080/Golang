// package main

// import "fmt"

// func main(){
// 	var a []int
// 	fmt.Println(a)
// 	fmt.Println(len(a))
// 	fmt.Println(cap(a))

// 	a=append(a, 10)
// 	fmt.Println(a)
// 	fmt.Println(len(a))
// 	fmt.Println(cap(a))
	
// 	b:=[]int{1,2,3,4,5}
// 	fmt.Println(b)
// 	fmt.Println(len(b))
// 	fmt.Println(cap(b))

// 	c:=make([]int,6)
// 	fmt.Println(c)
// 	fmt.Println(len(c))
// 	fmt.Println(cap(c))

// 	d:=make([]int,3,6)
// 	fmt.Println(d)
// 	fmt.Println(len(d))
// 	fmt.Println(cap(d))

// 	e:=[]int{1,2,3,4,5,6,7,8,9,10}
// 	fmt.Println(e)
// 	fmt.Println(len(e))
// 	fmt.Println(cap(e))

// 	f:=e[2:5]
// 	fmt.Println(f)
// 	fmt.Println(len(f))
// 	fmt.Println(cap(f))

// 	g:=e[2:5:7]
// 	fmt.Println(g)
// 	fmt.Println(len(g))
// 	fmt.Println(cap(g))

// 	h:=[][]int{
// 		{1,2,3},
// 		{4,5,6},
// 		{7,8,9},
// 	}
// 	fmt.Println(h)
// 	fmt.Println(len(h))
// 	fmt.Println(cap(h))
// }

package main                                // executable program

import (
	"fmt"
	"slices"
)

func main() {

	var a []int                               // declare empty slice (nil slice)
	fmt.Println(a)                            // prints []
	fmt.Println(len(a))                       // length = 0
	fmt.Println(cap(a))                       // capacity = 0

	a = append(a, 10)                         // append adds element, allocates memory
	fmt.Println(a)                            // [10]
	fmt.Println(len(a))                       // length = 1
	fmt.Println(cap(a))                       // capacity >= 1 (usually 1 or more)

	b := []int{1, 2, 3, 4, 5}                 // slice literal
	fmt.Println(b)
	fmt.Println(len(b))                       // length = 5
	fmt.Println(cap(b))                       // capacity = 5

	c := make([]int, 6)                       // make slice with length=6, capacity=6
	fmt.Println(c)                            // default values = 0
	fmt.Println(len(c))                       // 6
	fmt.Println(cap(c))                       // 6

	d := make([]int, 3, 6)                    // length=3, capacity=6
	fmt.Println(d)
	fmt.Println(len(d))                       // 3
	fmt.Println(cap(d))                       // 6

	e := []int{1,2,3,4,5,6,7,8,9,10}          // base slice
	fmt.Println(e)
	fmt.Println(len(e))                       // 10
	fmt.Println(cap(e))                       // 10

	f := e[2:5]                               // slice from index 2 to 4 (5 excluded)
	fmt.Println(f)                            // [3 4 5]
	fmt.Println(len(f))                       // 3
	fmt.Println(cap(f))                       // capacity from index 2 to end → 8

	g := e[2:5:7]                             // full slice expression (limit capacity)
	fmt.Println(g)                            // [3 4 5]
	fmt.Println(len(g))                       // 3
	fmt.Println(cap(g))                       // capacity = 7-2 = 5

	h := [][]int{                             // 2D slice (slice of slices)
		{1,2,3},
		{4,5,6},
		{7,8,9},
	}
	fmt.Println(h)
	fmt.Println(len(h))                       // 3 (rows)
	fmt.Println(cap(h))   
	
	t1 := []string{"g", "h", "i"}
    fmt.Println("dcl:", t1)


    t2 := []string{"g", "h", "i"}
    if slices.Equal(t1, t2) {
        fmt.Println("t == t2")
    }// capacity of outer slice
}