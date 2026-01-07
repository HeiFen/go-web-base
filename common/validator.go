package common

import (
	"fmt"
	"reflect"
	"strings"

	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/locales/zh"
	ut "github.com/go-playground/universal-translator"
	"github.com/go-playground/validator/v10"
	zh_translations "github.com/go-playground/validator/v10/translations/zh"
)

// Trans 定义一个全局翻译器
var Trans ut.Translator

// InitValidator 初始化校验器配置 (汉化)
func InitValidator() {
	// 1. 获取 Gin 的校验器引擎
	if v, ok := binding.Validator.Engine().(*validator.Validate); ok {
		// 2. 注册一个自定义方法，获取 JSON 的字段名 (默认是用 Struct 字段名，不好看)
		v.RegisterTagNameFunc(func(fld reflect.StructField) string {
			name := strings.SplitN(fld.Tag.Get("json"), ",", 2)[0]
			if name == "-" {
				return ""
			}
			return name
		})

		// 3. 初始化翻译器
		zhT := zh.New()
		uni := ut.New(zhT, zhT)
		var found bool
		Trans, found = uni.GetTranslator("zh")
		if !found {
			fmt.Println("validator 翻译器初始化失败")
			return
		}

		// 4. 注册中文翻译
		if err := zh_translations.RegisterDefaultTranslations(v, Trans); err != nil {
			fmt.Println("validator 注册中文翻译失败:", err)
		}

		fmt.Println("✅ 校验器已汉化")
	}
}

// Translate 辅助函数：将校验错误转换为 map 或 string
// 这里我们简单点，只返回第一个错误信息
func GetValidMsg(err error) string {
	// 如果是校验错误类型
	if errs, ok := err.(validator.ValidationErrors); ok {
		// 返回翻译后的第一个错误
		// errs[0].Translate(Trans) 会返回 "Name 必填" 这种格式
		for _, e := range errs {
			return e.Translate(Trans)
		}
	}
	return err.Error()
}
