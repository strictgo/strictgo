package a

type counter int

func (counter) value() {} // want "give the method receiver a name"

func (*counter) pointer() {} // want "give the method receiver a name"

func (_ *counter) blank() {} // want "give the method receiver a name"

func (count counter) namedUnused() {}

func (count *counter) namedUsed() { *count++ }

type box[T any] struct{}

func (box[T]) generic() {} // want "give the method receiver a name"

func (container *box[T]) namedGeneric() {}

type service interface {
	handle(int)
}

func function(int) {}
