package main

import (
	"github.com/haasted/adventofcode26/internal/collect"
	"github.com/haasted/adventofcode26/internal/io"
)

func main() {
	inputs := io.LoadInput()
	inputLine := collect.GetOnlyElement(inputs)

	instructions := parseProgram(inputLine)
	numbers := make(map[int]bool)

	// Count all the ways to obtain numbers with 1, 2 and 3 keypresses
	for presses := 1; presses <= 3; presses++ {
		for program := range collect.Permute(instructions, presses) {
			val := execute(program...)
			numbers[val] = true
		}
	}

	sum := 0
	for k := range numbers {
		sum += k
	}

	println("Sum of all numbers", sum)

	// TODO Tree seems like overkill. Could be implemented with a queue of "to be processed" numbers with a
	// TODO map guarding it against already checked values
	buildTree(instructions)

	// Part II

	// Algo....
	// Guess we can just keep filling up the map...
	// Brute-force? Let it run with random operations for 30 seconds?
	// Tree structure?!
	// - Start with 0 - all operations below are connections. Next leaf is value.
	// - Traverse tree. Cut off connections to further leaves when an operation would take it above 4 digits....
	// - Mark a branch as visited once everything below is checked.
	// - When a new value is reached, insert it to the top of the tree

	// Use the permutation above, but with longer lists and hope it exhausts all possible values.
	// Discarded brute-force approach:
	// for presses := 1; presses <= 9; presses++ {
	// 	println(" --- Calculating presses", presses)
	// 	for program := range collect.Permute(instructions, presses) {
	// 		val := 0
	// 		for _, instruction := range program {
	// 			tmpval := instruction.do(val)
	// 			if tmpval > 9999 {
	// 				continue
	// 			}

	// 			val = tmpval
	// 			numbers[val] = true
	// 		}
	// 	}
	// }

	// sum = 0
	// for k := range numbers {
	// 	sum += k
	// }

	// println("Sum of all numbers, part II", sum)
	// 49937427 <- Wrong. Too high.
	// 4173878 <- wrong ... No hint given....
	// 40354128 <- Correct! Tree impl
	// 40277579 <- too low....
	// 39752288 <- Wrong. Too low.

}

func buildTree(instructions []operation) {
	tree := collect.CreateTree(0, false)

	// Apply operations
	for {
		tree.Walk(func(val int, processed *bool) bool {
			if *processed {
				return true
			}

			for _, op := range instructions {
				newVal := op.do(val)
				if newVal > 9999 {
					continue
				}

				tree.Insert(newVal, false)
			}

			*processed = true
			return true
		})

		count, finished := countAndAllProcessed(tree)
		println(count, finished)
		if finished {
			break
		}
	}

	sum := sumKeys(tree)
	println("Sum?", sum)
}

func sumKeys(tree *collect.TreeNode[int, bool]) (sum int) {
	tree.Walk(func(i int, _ *bool) bool {
		sum += i
		return true
	})

	return
}

func countAndAllProcessed(tree *collect.TreeNode[int, bool]) (int, bool) {
	count := 0
	allProcessed := true

	tree.Walk(func(i int, processed *bool) bool {
		count++
		if !*processed {
			allProcessed = false
		}
		return true
	})

	return count, allProcessed
}
