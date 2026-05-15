package database

type Operator string

const (
	OperatorEqual              Operator = "="
	OperatorNotEqual           Operator = "!="
	OperatorGreaterThan        Operator = ">"
	OperatorGreaterThanOrEqual Operator = ">="
	OperatorLessThan           Operator = "<"
	OperatorLessThanOrEqual    Operator = "<="
	OperatorLike               Operator = "LIKE"
	OperatorNotLike            Operator = "NOT LIKE"
	OperatorILike              Operator = "ILIKE" // case-insensitive LIKE
	OperatorIn                 Operator = "IN"
	OperatorNotIn              Operator = "NOT IN"
	OperatorIsNull             Operator = "IS NULL"
	OperatorIsNotNull          Operator = "IS NOT NULL"
)

type SortOrder string

const (
	SortOrderAsc  SortOrder = "ASC"
	SortOrderDesc SortOrder = "DESC"
)

type Filter struct {
	Field    string      `json:"field" binding:"required,min=1" example:"field"`
	Operator Operator    `json:"operator" binding:"required,oneof= = != > >= < <= LIKE NOT LIKE ILIKE IN NOT IN IS NULL IS NOT NULL" enums:"=,!=,>,>=,<,<=,LIKE,NOT LIKE,ILIKE,IN,NOT IN,IS NULL,IS NOT NULL"  example:"=" swaggertype:"string"`
	Value    interface{} `json:"value,omitempty"`
} // @name Filter

type Sort struct {
	Field string    `json:"field" binding:"required,min=1" example:"created_at"`
	Order SortOrder `json:"order" binding:"required,oneof=ASC DESC" enums:"ASC,DESC" example:"ASC" swaggertype:"string"`
} // @name Sort

type QueryParam struct {
	Filters []Filter `json:"filters,omitempty"`
	Sorts   []Sort   `json:"sorts,omitempty"`
	Page    *int     `json:"page"`
	Size    *int     `json:"size"`
} // @name QueryParam
