package utils

import "reflect"

func GetTags(v interface{}) map[string]map[string]string {
	allTags := make(map[string]map[string]string)

	t := reflect.TypeOf(v)
	if t.Kind() == reflect.Ptr {
		t = t.Elem()
	}
	if t.Kind() != reflect.Struct {
		return allTags
	}

	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)

		// Создаем теги для текущего поля (родительского)
		fieldTags := make(map[string]string)
		tag := field.Tag
		// Добавляем название поля
		fieldTags["field"] = field.Name

		// Получаем теги для текущего поля
		if value, ok := tag.Lookup("json"); ok {
			fieldTags["json"] = value
		}
		if value, ok := tag.Lookup("db"); ok {
			fieldTags["db"] = value
		}
		if value, ok := tag.Lookup("gorm"); ok {
			fieldTags["gorm"] = value
		}

		allTags[field.Name] = fieldTags
	}

	return allTags
}
