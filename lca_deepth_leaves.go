package main

type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

func DFS(node *TreeNode) (int, *TreeNode) {
	if node == nil {
		return 0, nil
	}
	leftDepth, leftLCA := DFS(node.Left)
	rightDepth, rightLCA := DFS(node.Right)

	if leftDepth == rightDepth {
		return leftDepth + 1, node
	}
	if leftDepth > rightDepth {
		return leftDepth + 1, leftLCA
	}
	return rightDepth + 1, rightLCA
}

func lcaDeepestLeaves(root *TreeNode) *TreeNode {
	_, result := DFS(root)
	return result
}
