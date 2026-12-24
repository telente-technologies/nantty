package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

type ProviderMoneyLeg struct {
	ent.Schema
}

func (ProviderMoneyLeg) Annotations() []schema.Annotation {
	return []schema.Annotation{entsql.Checks(map[string]string{
		"provider_money_legs_amount_positive":  "amount_minor > 0",
		"provider_money_legs_fee_not_negative": "fee_minor >= 0",
	})}
}

func (ProviderMoneyLeg) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeOrderedIdentifierMixin{}}
}

func (ProviderMoneyLeg) Fields() []ent.Field {
	return []ent.Field{
		field.String("operation_type").NotEmpty().MaxLen(20).Immutable(),
		field.String("operation_reference").NotEmpty().MaxLen(120).Immutable(),
		field.String("provider").NotEmpty().MaxLen(40).Immutable(),
		field.String("leg").NotEmpty().MaxLen(20).Immutable(),
		field.String("idempotency_key").NotEmpty().MaxLen(140).Immutable(),
		field.String("source_ref").MaxLen(120).Default("").Immutable(),
		field.String("destination_ref").MaxLen(120).Default("").Immutable(),
		field.Int64("amount_minor").Immutable(),
		field.Int64("fee_minor").Default(0).Immutable(),
		field.String("currency").NotEmpty().MaxLen(3).Immutable(),
		field.Enum("status").Values("intent", "processing", "pending", "succeeded", "failed", "reconciliation_required").Default("intent"),
		field.String("provider_id").MaxLen(120).Default(""),
		field.String("outcome").MaxLen(40).Default(""),
		field.String("failure_reason").MaxLen(300).Default(""),
		field.String("reconciliation_reason").MaxLen(500).Default(""),
		field.Int("attempts").Default(0),
		field.Time("claimed_at").Optional().Nillable(),
		field.Time("submitted_at").Optional().Nillable(),
		field.Time("finished_at").Optional().Nillable(),
		field.Time("updated_at").Default(time.Now).UpdateDefault(time.Now),
	}
}

func (ProviderMoneyLeg) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("operation_type", "operation_reference", "leg").Unique(),
		index.Fields("idempotency_key").Unique(),
		index.Fields("status", "updated_at"),
	}
}
