package protoenum

import (
	"github.com/yylego/erero"
	"google.golang.org/protobuf/reflect/protoreflect"
)

// ResolveByProto is GetByProto that names the enum and the value when it finds no element
// Use it where a miss is a fault, e.g. rese.P1(enums.ResolveByProto(v)).Basic(); use GetByProto to branch on a miss
//
// ResolveByProto 同 GetByProto，查不到时返回错误，点名是哪个枚举、哪个值
// 查不到就属于故障时用它，如 rese.P1(enums.ResolveByProto(v)).Basic()；要按查不到分支时用 GetByProto
func (c *Enums[P, B, M]) ResolveByProto(proto P) (*Enum[P, B, M], error) {
	if res, ok := c.mapProtoEnum[proto]; ok {
		return res, nil
	}
	return nil, erero.Errorf("ENUM %s HAS NO ELEMENT WITH PROTO VALUE %v", c.enumName(), proto)
}

// ResolveByCode is GetByCode that names the enum and the value when it finds no element
//
// ResolveByCode 同 GetByCode，查不到时返回错误，点名是哪个枚举、哪个值
func (c *Enums[P, B, M]) ResolveByCode(code int32) (*Enum[P, B, M], error) {
	if res, ok := c.mapCode2Enum[code]; ok {
		return res, nil
	}
	return nil, erero.Errorf("ENUM %s HAS NO ELEMENT WITH CODE %d", c.enumName(), code)
}

// ResolveByName is GetByName that names the enum and the value when it finds no element
//
// ResolveByName 同 GetByName，查不到时返回错误，点名是哪个枚举、哪个值
func (c *Enums[P, B, M]) ResolveByName(name string) (*Enum[P, B, M], error) {
	if res, ok := c.mapName2Enum[name]; ok {
		return res, nil
	}
	return nil, erero.Errorf("ENUM %s HAS NO ELEMENT WITH NAME %q", c.enumName(), name)
}

// ResolveByBasic is GetByBasic that names the enum and the value when it finds no element
// %#v quotes string values, so a blank value stays visible
//
// ResolveByBasic 同 GetByBasic，查不到时返回错误，点名是哪个枚举、哪个值
// %#v 给字符串值加引号，空值也看得见
func (c *Enums[P, B, M]) ResolveByBasic(basic B) (*Enum[P, B, M], error) {
	if res, ok := c.mapBasicEnum[basic]; ok {
		return res, nil
	}
	return nil, erero.Errorf("ENUM %s HAS NO ELEMENT WITH BASIC VALUE %#v", c.enumName(), basic)
}

// enumName returns the enum name with its proto package, used in messages
//
// enumName 返回带 proto 包名的枚举名，用在报错信息里
func (c *Enums[P, B, M]) enumName() protoreflect.FullName {
	var zero P
	return zero.Descriptor().FullName()
}
