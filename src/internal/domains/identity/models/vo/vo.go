package vo

type StringValuer interface {
	String() string
}

type Nullable[T StringValuer] struct {
	Value T
	Valid bool
}

func New[T StringValuer](v T) Nullable[T] {
	if v.String() == "" {
		return Nullable[T]{Valid: false}
	}
	return Nullable[T]{Value: v, Valid: true}
}

func NewSomeVO[T StringValuer](value T) Nullable[T] {
	return Nullable[T]{Value: value, Valid: true}
}

func NewNoneVO[T StringValuer]() Nullable[T] {
	var zero T
	return Nullable[T]{Value: zero, Valid: false}
}

func (n Nullable[T]) Ptr() *string {
	if !n.Valid {
		return nil
	}
	s := n.Value.String()
	return &s
}

func (n Nullable[T]) String() string {
	if !n.Valid {
		return ""
	}
	return n.Value.String()
}

type Name string

func (n Name) String() string { return string(n) }
