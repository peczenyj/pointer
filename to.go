//go:build !go1.26

package pointer

// To returns a pointer to an object of a given type.
//
//	p := pointer.To(64) // assume type is int
//
//	fmt.Printf("return a pointer to %T with value %v", *p, *p)
//
// Outputs: "return a pointer to int with value 64"
func To[V any](object V) *V {
	return &object
}
