package geecache

// A ByteView holds an immutable view of bytes. 保护字节数据不被修改
type ByteView struct { //ByteView 持有一个字节切片 b []byte,但通过设计模式确保外部无法直接修改内部数据
	b []byte //小写字母开头，包外不可访问
}

// Len returns the view's length
func (v ByteView) Len() int {
	return len(v.b)
}

// ByteSlice returns a copy of the data as a byte slice.
func (v ByteView) ByteSlice() []byte {
	return cloneBytes(v.b)
} //所有返回数据的方法都返回副本而非原始引用:

// String returns the data as a string, making a copy if necessary.
func (v ByteView) String() string {
	return string(v.b)
}

func cloneBytes(b []byte) []byte {
	c := make([]byte, len(b))
	copy(c, b)
	return c
}
