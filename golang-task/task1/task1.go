package task1

import "sort"

func SingleNumber(nums []int) int {
	nummap := make(map[int]int)
	for _, num := range nums {
		nummap[num]++
	}
	for k, v := range nummap {
		if v == 1 {
			return k
		}
	}
	return 0
}

func isValid(str string) bool {
	stack := make([]rune, 0)
	pairs := map[rune]rune{'(': ')', '{': '}', '[': ']'}
	for _, char := range str {
		if char == '(' || char == '[' || char == '{' {
			stack = append(stack, char)
		} else {
			if len(stack) == 0 {
				return false
			}
			top := stack[len(stack)-1]
			if top != pairs[char] {
				return false
			}
			stack = stack[:len(stack)-1]
		}
	}
	return len(stack) == 0
}

func plusOne(num []int) []int {

	number := arrayToNumber(num)

	number++

	arr := numberToDigits(number)

	return arr
}

func arrayToNumber(num []int) int {
	if len(num) == 0 {
		return 0
	}

	number := 0

	for _, v := range num {
		number = number*10 + v
	}
	return number
}

func numberToDigits(num int) []int {
	if num == 0 {
		return []int{0}
	}

	var numbers []int

	for num > 0 {
		number := num % 10
		numbers = append([]int{number}, numbers...)
		num = num / 10
	}

	return numbers
}

func removeDuplicates(nums []int) int {
	if len(nums) == 0 {
		return 0
	}

	slow := 0
	for fast := 1; fast < len(nums); fast++ {
		if nums[fast] != nums[slow] {
			slow++
			nums[slow] = nums[fast]
		}
	}

	return slow + 1
}
func longestPulicPrefix(strs []string) string {
	if len(strs) == 0 {
		return ""
	}
	for i := 0; i < len(strs[0]); i++ {
		char := strs[0][i]

		for j := 1; j < len(strs); j++ {
			if i >= len(strs[j]) || strs[j][i] != char {
				return strs[0][:i]
			}
		}
	}
	return strs[0]
}

func merge(intervals [][]int) [][]int {
	if len(intervals) <= 1 {
		return intervals
	}

	sort.Slice(intervals, func(i, j int) bool {
		return intervals[i][0] < intervals[j][0]
	})

	result := [][]int{intervals[0]}

	for i := 1; i < len(intervals); i++ {
		current := intervals[i]
		last := result[len(result)-1]

		if current[0] <= last[1] {
			if current[1] > last[1] {
				last[1] = current[1]
			}
		} else {
			result = append(result, current)
		}
	}

	return result
}

func twoSum(nums []int, target int) []int {
	for i := 0; i < len(nums); i++ {
		for j := i + 1; j < len(nums); j++ {
			if nums[i]+nums[j] == target {
				return []int{i, j}
			}
		}
	}
	return nil
}
