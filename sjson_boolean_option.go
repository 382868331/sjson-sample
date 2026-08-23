package sjson

import (
	"errors"
)

func sjsonBooleanOption(value string)(bool,error){
	if value=="true"{return true,nil};if value=="false"{return false,nil}
	return false,errors.New("invalid boolean")
}
