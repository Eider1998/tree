package main

import "fmt"

type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

func lcaDeepestLeaves(root *TreeNode) (int, *TreeNode) {
	// 递归函数，返回当前子树的最大深度和LCA
	var dfs func(node *TreeNode) (int, *TreeNode)
	dfs = func(node *TreeNode) (int, *TreeNode) {
		if node == nil {
			return 0, nil
		}

		leftDepth, leftCLA := dfs(node.Left)
		rightDepth, rightCLA := dfs(node.Right)

		// 如果左右子树高度相同，当前节点就是LCA
		if leftDepth == rightDepth {
			return leftDepth + 1, node
		}
		if leftDepth > rightDepth {
			return leftDepth + 1, leftCLA
		}
		return rightDepth + 1, rightCLA
	}

	depth, rootLCA := dfs(root)
	return depth, rootLCA
}

func main() {
	root := &TreeNode{Val: 3}
	root.Left = &TreeNode{Val: 5}
	root.Left.Left = &TreeNode{Val: 6}
	root.Left.Right = &TreeNode{Val: 2}
	root.Right = &TreeNode{Val: 1}
	root.Left.Right.Left = &TreeNode{Val: 7}
	root.Left.Right.Right = &TreeNode{Val: 4}
	root.Right.Left = &TreeNode{Val: 0}
	root.Right.Right = &TreeNode{Val: 8}

	depth, result := lcaDeepestLeaves(root)
	if result != nil {
		fmt.Println("LCA Deepest Leaves:", result.Val, ", left leaves: ", result.Left.Val, ", right leaves: ", result.Right.Val, ", depth is: ", depth)

	}

}
