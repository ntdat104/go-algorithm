package main

import (
	"fmt"

	"github.com/ntdat104/go-algorithm/pkg"
)

func main() {
	fmt.Println("--- Generic DynamicArray Demonstration with Error Handling ---")

	// 1. DynamicArray of integers
	fmt.Println("\n--- DynamicArray of Integers ---")
	daInt := pkg.NewDynamicArray[int](2) // Specify type parameter [int]
	daInt.Pushback(10)
	daInt.Pushback(20)
	fmt.Println(daInt)
	daInt.Pushback(30) // Triggers resize
	fmt.Println(daInt)

	// Get element with error handling
	val, err := daInt.Get(1)
	if err != nil {
		fmt.Printf("Error getting element: %v\n", err)
	} else {
		fmt.Printf("Get(1): %d\n", val)
	}

	// Set element with error handling
	err = daInt.Set(0, 5)
	if err != nil {
		fmt.Printf("Error setting element: %v\n", err)
	} else {
		fmt.Println(daInt)
	}

	// Popback elements with error handling
	for i := 0; i < 4; i++ { // Try to pop one more than available to trigger error
		val, err := daInt.Popback()
		if err != nil {
			fmt.Printf("Error popping: %v\n", err)
			break // Stop popping if array is empty
		} else {
			fmt.Printf("Popped: %d, Array: %v\n", val, daInt)
		}
	}

	// 2. DynamicArray of strings
	fmt.Println("\n--- DynamicArray of Strings ---")
	daString := pkg.NewDynamicArray[string](1) // Specify type parameter [string]
	daString.Pushback("Hello")
	daString.Pushback("World") // Triggers resize
	fmt.Println(daString)
	daString.Pushback("Go")
	fmt.Println(daString)

	// Get element out of bounds
	strVal, err := daString.Get(100)
	if err != nil {
		fmt.Printf("Error getting element at index 100: %v\n", err) // Expected error
	} else {
		fmt.Printf("Get(100): %s\n", strVal)
	}

	// Set element out of bounds
	err = daString.Set(-1, "Invalid")
	if err != nil {
		fmt.Printf("Error setting element at index -1: %v\n", err) // Expected error
	} else {
		fmt.Println(daString)
	}

	// Pop from empty array (after popping all valid elements)
	for i := 0; i < 4; i++ {
		_, err := daString.Popback()
		if err != nil {
			fmt.Printf("Error popping from daString: %v\n", err) // Expected error eventually
			break
		}
	}

	fmt.Println("--- Generic LinkedList Demonstration with Error Handling ---")

	// 1. LinkedList of integers
	fmt.Println("\n--- LinkedList of Integers ---")
	llInt := pkg.NewLinkedList[int]() // Specify type parameter [int]
	llInt.InsertHead(10)
	llInt.InsertTail(20)
	llInt.InsertHead(5)
	llInt.InsertTail(30)
	fmt.Println(llInt) // Expected: {Values: [5 10 20 30], Size: 4}

	// Get element with error handling
	val, err = llInt.Get(2)
	if err != nil {
		fmt.Printf("Error getting element: %v\n", err)
	} else {
		fmt.Printf("Get(2): %d\n", val) // Expected: 20
	}

	val, err = llInt.Get(100) // Out of bounds
	if err != nil {
		fmt.Printf("Error getting element at index 100: %v\n", err) // Expected error
	} else {
		fmt.Printf("Get(100): %d\n", val)
	}

	// Remove elements
	fmt.Printf("Before remove: %s\n", llInt)
	removed := llInt.Remove(1)                                       // Remove 10 (at index 1)
	fmt.Printf("Removed at index 1: %t, List: %s\n", removed, llInt) // Expected: true, [5 20 30]

	removed = llInt.Remove(0)                                        // Remove 5 (new head)
	fmt.Printf("Removed at index 0: %t, List: %s\n", removed, llInt) // Expected: true, [20 30]

	removed = llInt.Remove(10)                                        // Out of bounds
	fmt.Printf("Removed at index 10: %t, List: %s\n", removed, llInt) // Expected: false

	// 2. LinkedList of strings
	fmt.Println("\n--- LinkedList of Strings ---")
	llString := pkg.NewLinkedList[string]() // Specify type parameter [string]
	llString.InsertTail("Apple")
	llString.InsertHead("Banana")
	llString.InsertTail("Cherry")
	fmt.Println(llString) // Expected: {Values: [Banana Apple Cherry], Size: 3}

	strVal, err = llString.Get(0)
	if err != nil {
		fmt.Printf("Error getting element: %v\n", err)
	} else {
		fmt.Printf("Get(0): %s\n", strVal) // Expected: Banana
	}

	removed = llString.Remove(2)                                        // Remove Cherry
	fmt.Printf("Removed at index 2: %t, List: %s\n", removed, llString) // Expected: true, [Banana Apple]

	removed = llString.Remove(0)                                        // Remove Banana
	fmt.Printf("Removed at index 0: %t, List: %s\n", removed, llString) // Expected: true, [Apple]

	removed = llString.Remove(0)                                        // Remove Apple
	fmt.Printf("Removed at index 0: %t, List: %s\n", removed, llString) // Expected: true, []

	removed = llString.Remove(0)                                                        // Remove from empty list
	fmt.Printf("Removed at index 0 from empty list: %t, List: %s\n", removed, llString) // Expected: false
}
