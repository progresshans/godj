package modeldef

import "github.com/progresshans/godj/schema"

func Applications() []schema.Definition {
	return []schema.Definition{{AppLabel: "site", Models: []schema.Model{{
		Name: "appointment", GoName: "Appointment", Fields: []schema.Field{
			schema.CharField("title", "Title", 80),
			schema.DateTimeField("starts_at", "StartsAt"),
		},
	}}}}
}
