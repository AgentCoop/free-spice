package expression

import "fmt"

// Walk visits each distinct node identity once, in preorder, after validating
// the tree. Shared subtrees are not revisited. Use Child/Children for
// occurrence-sensitive traversal. Visitor errors stop traversal.
func Walk(root Expression, visit func(Expression) error) error {
	if visit == nil {
		return fmt.Errorf("nil expression visitor")
	}
	if err := Validate(root); err != nil {
		return err
	}
	seen := make(map[Expression]bool)
	var walk func(Expression) error
	walk = func(e Expression) error {
		if seen[e] {
			return nil
		}
		seen[e] = true
		if err := visit(e); err != nil {
			return err
		}
		for i := 0; i < e.Arity(); i++ {
			child, _ := e.Child(i)
			if err := walk(child); err != nil {
				return err
			}
		}
		return nil
	}
	return walk(root)
}
