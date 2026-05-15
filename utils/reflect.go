package utils

import "reflect"

func GetTypeName(v interface{}) string {
	if v == nil {
		return "nil"
	}

	t := reflect.TypeOf(v)

	// Для указателей получаем базовый тип
	for t.Kind() == reflect.Ptr {
		t = t.Elem()
	}

	return t.Name()
}
