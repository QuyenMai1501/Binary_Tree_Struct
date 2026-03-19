package main

import (
	"fmt"
)

func main() {
	values := []int{50, 30, 70, 20, 40, 60, 80}
	values2 := []int{60, 30, 70, 20, 40, 60, 80}
	// s := values[0:]
	// s2 := values2[0:]
	// if slices.Equal(s, s2) {
	// 	fmt.Println("Hai mảng giống nhau")
	// } else {
	// 	fmt.Println("Hai mảng khác nhau")

	// }

	root := BuildTreeNode(values)
	root2 := BuildTreeNode(values2)
	fmt.Println("In-Order1: ")
	InOrder(root)
	fmt.Println("In-Order2: ")
	InOrder(root2)
	fmt.Println("In-Order-Desc: ")
	InOrderDesc(root)

	fmt.Println("Equal(values & values2)", CompareTreeValues(root, root2))
}

type TreeNode struct {
	Value int
	Left  *TreeNode
	Right *TreeNode
}

func InsertTreeNode(root *TreeNode, value int) *TreeNode {
	if root == nil {
		return &TreeNode{Value: value}
	}

	if value < root.Value {
		root.Left = InsertTreeNode(root.Left, value)
	} else {
		root.Right = InsertTreeNode(root.Right, value)
	}
	return root
}

func BuildTreeNode(values []int) *TreeNode {
	var root *TreeNode
	for _, v := range values {
		root = InsertTreeNode(root, v)
	}
	return root
}

// Duyệt tree và print ASC
func InOrder(root *TreeNode) {
	if root != nil {
		InOrder(root.Left)
		fmt.Println(root.Value, " ")
		InOrder(root.Right)
	}
}

//NOTE: Duyệt tree và print DESC
func InOrderDesc(root *TreeNode)  {
	if root != nil {
		InOrderDesc(root.Right)
		fmt.Println(root.Value, " ")
		InOrderDesc(root.Left)
	}
}

// Gửi giá trị theo thứ tự của In-Order vào Channel
func TraversAndSend(t *TreeNode, ch chan int) {
	if t == nil {
		return
	}
	TraversAndSend(t.Left, ch)
	ch <- t.Value
	TraversAndSend(t.Right, ch)
}

// So sánh giá trị của hai cây nhị phân
func CompareTreeValues(t1, t2 *TreeNode) bool {
	ch1 := make(chan int)
	ch2 := make(chan int)

	go func ()  {
		TraversAndSend(t1, ch1)
		close(ch1)
	}()

	go func ()  {
		TraversAndSend(t2, ch2)
		close(ch2)
	}()

	for {
		v1, ok1 := <-ch1
		v2, ok2 := <-ch2

		if ok1 != ok2 || v1 != v2 {
			return false
		}

		if !ok1 {
			break
		}
	}
	return true
}