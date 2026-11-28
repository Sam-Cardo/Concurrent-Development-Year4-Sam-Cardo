//samples(2).go
//Copyright (C) 2026 Samuel Cardo

// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU General Public License for more details.
//
// You should have received a copy of the GNU General Public License
// along with this program.  If not, see <http://www.gnu.org/licenses/>.

// --------------------------------------------
// Author: Samuel Cardo (C00328718@setu.ie)
// Created on 21/09/26
// --------------------------------------------
package main

import (
	"fmt"
)

/*
factorial calculates the factorial of a given number.

It uses a loop to multiply the number by each positive
integer below it, producing the factorial result.

Zero returns 1, following the mathematical definition
of 0! = 1. Negative numbers return 0 because factorials
are not defined for negative integers.

The result is returned as an int64.
*/
func factorial(N int64) int64 {

    if N < 0 {
        return 0
    }

    ans := int64(1)

    for i := int64(1); i <= N; i++ {
        ans = ans * i
    }

    return ans
}

/*
fib calculates the Fibonacci number at a given position.

It uses recursion by calling itself with the two previous
positions and adding their results together.

The first two positions return 1, providing the starting
values for the Fibonacci sequence.
*/
func fib(N int) int {
    if N <= 0 {
        return 0
    }

    if N <= 2 {
        return 1
    }

    return fib(N-1) + fib(N-2)
}

/*
applyMap applies a function to every element in an integer slice.

It accepts a function as an argument, allowing the same
function to be applied to every element without needing
to know what operation that function performs.

Each element in the original slice is replaced with
the result returned by the supplied function.
*/

func applyMap(theFun func(int) int, theArray []int) {
	for i := range len(theArray) {
		theArray[i] = theFun(theArray[i])
	}
}

/*
main demonstrates factorial calculations, Fibonacci
recursion, anonymous functions, and passing functions
as arguments.

It asks the user to enter numbers and displays their
factorial and Fibonacci results until zero is entered.

It then creates an anonymous function that adds one
to a number and demonstrates calling it directly.

Finally, it creates an integer slice and passes the
addOne function to applyMap to increase every element
in the slice by one.
*/

func main() {
	var num int64
	num = 1
	for num != 0 {
		fmt.Print("Enter a number:")
		fmt.Scanln(&num)
		result := factorial(num)
		fmt.Println("the factorial is: ", result)
		fmt.Println("the fibonacci is:", fib(int(num)))
	}
	addOne := func(N int) int {
		return N + 1
	}
	X := addOne(9)
	fmt.Println(X)
	myArray := make([]int, 4)
	myArray[0] = 1
	myArray[1] = 2
	myArray[2] = 3
	myArray[3] = 4
	fmt.Println(myArray)
	applyMap(addOne, myArray)
	fmt.Println(myArray)

}
