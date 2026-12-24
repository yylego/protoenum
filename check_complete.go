package protoenum

import (
	"strings"

	"github.com/yylego/erero"
)

// CheckComplete checks that each value the proto enum declares has an element in the collection
// Use it once during construction, like WithDefault, so a value added to the proto and not mapped here
// shows up when the program starts, not when a request first carries that value
// Panics naming the values that have no element
//
// CheckComplete 检查 proto 枚举声明的每个值在集合里都有对应元素
// 跟 WithDefault 一样在构造时调用一次：proto 里加了新值、这里忘了登记，程序启动时就能发现，
// 不用等到第一个带着这个值的请求进来
// 有值没登记时 panic，并点名是哪些值
func (c *Enums[P, B, M]) CheckComplete() *Enums[P, B, M] {
	return c.checkComplete(false)
}

// CheckNonZeroComplete is CheckComplete where the zero value must have no element
// Use it when the zero value means "not set": GetByProto then misses on a request that omits the value,
// with no need to compare against the zero value each time, and ListEnums gives just the usable ones
// Panics when the zero value has an element, too
//
// CheckNonZeroComplete 同 CheckComplete，但零值必须不登记
// 零值表示“漏传”时用它：漏传的请求用 GetByProto 就查不到，调用处不必再跟零值比一次，
// ListEnums 列出来的也都是可选的值
// 零值被登记时同样 panic
func (c *Enums[P, B, M]) CheckNonZeroComplete() *Enums[P, B, M] {
	return c.checkComplete(true)
}

// checkComplete panics naming the declared values that have no element
//
// checkComplete 有声明的值没登记时 panic 并点名
func (c *Enums[P, B, M]) checkComplete(skipZero bool) *Enums[P, B, M] {
	var zero P
	enumDesc := zero.Descriptor()

	var missing []string
	values := enumDesc.Values()
	for idx := range values.Len() {
		value := values.Get(idx)
		_, mapped := c.mapCode2Enum[int32(value.Number())]
		if skipZero && value.Number() == 0 {
			if mapped {
				panic(erero.Errorf("ENUM %s HAS AN ELEMENT WITH THE ZERO VALUE %s, WHICH MUST STAY UNMAPPED", enumDesc.FullName(), value.Name()))
			}
			continue
		}
		if !mapped {
			missing = append(missing, string(value.Name()))
		}
	}
	if len(missing) > 0 {
		panic(erero.Errorf("ENUM %s HAS VALUES WITHOUT AN ELEMENT: %s", enumDesc.FullName(), strings.Join(missing, ", ")))
	}
	return c
}
