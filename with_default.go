package protoenum

import (
	"github.com/yylego/erero"
)

// WithDefault fixes the first element as the default; GetByXxxFallbackDefault returns it on a miss
// Use it once during construction; without it the collection carries no default
// Panics when the collection has no elements / a default is present
//
// WithDefault 把首元素固定为默认值，GetByXxxFallbackDefault 查不到时返回它
// 构造时调用一次即可；不调用则集合没有默认值
// 当集合为空或默认值已存在时 panic
func (c *Enums[P, B, M]) WithDefault() *Enums[P, B, M] {
	if len(c.enumElements) == 0 {
		panic(erero.Errorf("ENUM %s HAS NO ELEMENTS TO USE AS THE DEFAULT", c.enumName()))
	}
	if c.defaultValue != nil {
		panic(erero.Errorf("ENUM %s HAS A DEFAULT ALREADY: %s", c.enumName(), c.defaultValue.Name()))
	}
	c.defaultValue = c.enumElements[0]
	return c
}
