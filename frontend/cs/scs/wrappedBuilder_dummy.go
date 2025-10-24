package scs

import (
	"github.com/consensys/gnark/constraint"
	"github.com/consensys/gnark/constraint/solver"
	"github.com/consensys/gnark/frontend"
	"github.com/consensys/gnark/frontend/schema"
	"math/big"
)

func (w *WrappedBuilder[E]) Add(i1, i2 frontend.Variable, in ...frontend.Variable) frontend.Variable {
	return w.innerBuilder.Add(i1, i2, in...)
}

func (w *WrappedBuilder[E]) MulAcc(a, b, c frontend.Variable) frontend.Variable {
	return w.MulAcc(a, b, c)
}

func (w *WrappedBuilder[E]) Neg(i1 frontend.Variable) frontend.Variable {
	return w.innerBuilder.Neg(i1)
}

func (w *WrappedBuilder[E]) Sub(i1, i2 frontend.Variable, in ...frontend.Variable) frontend.Variable {
	return w.innerBuilder.Sub(i1, i2, in...)
}

func (w *WrappedBuilder[E]) Mul(i1, i2 frontend.Variable, in ...frontend.Variable) frontend.Variable {
	return w.innerBuilder.Mul(i1, i2, in...)
}

func (w *WrappedBuilder[E]) DivUnchecked(i1, i2 frontend.Variable) frontend.Variable {
	return w.innerBuilder.DivUnchecked(i1, i2)
}

func (w *WrappedBuilder[E]) Div(i1, i2 frontend.Variable) frontend.Variable {
	return w.innerBuilder.Div(i1, i2)
}

func (w *WrappedBuilder[E]) Inverse(i1 frontend.Variable) frontend.Variable {
	return w.innerBuilder.Inverse(i1)
}

func (w *WrappedBuilder[E]) ToBinary(i1 frontend.Variable, n ...int) []frontend.Variable {
	return w.innerBuilder.ToBinary(i1, n...)
}

func (w *WrappedBuilder[E]) FromBinary(b ...frontend.Variable) frontend.Variable {
	return w.innerBuilder.FromBinary(b...)
}

func (w *WrappedBuilder[E]) Xor(a, b frontend.Variable) frontend.Variable {
	return w.innerBuilder.Xor(a, b)
}

func (w *WrappedBuilder[E]) Or(a, b frontend.Variable) frontend.Variable {
	return w.innerBuilder.Or(a, b)
}

func (w *WrappedBuilder[E]) And(a, b frontend.Variable) frontend.Variable {
	return w.innerBuilder.And(a, b)
}

func (w *WrappedBuilder[E]) Select(b frontend.Variable, i1, i2 frontend.Variable) frontend.Variable {
	return w.innerBuilder.Select(b, i1, i2)
}

func (w *WrappedBuilder[E]) Lookup2(b0, b1 frontend.Variable, i0, i1, i2, i3 frontend.Variable) frontend.Variable {
	return w.innerBuilder.Lookup2(b0, b1, i0, i1, i2, i3)
}

func (w *WrappedBuilder[E]) IsZero(i1 frontend.Variable) frontend.Variable {
	return w.innerBuilder.IsZero(i1)
}

func (w *WrappedBuilder[E]) Cmp(i1, i2 frontend.Variable) frontend.Variable {
	return w.innerBuilder.Cmp(i1, i2)
}

func (w *WrappedBuilder[E]) AssertIsEqual(i1, i2 frontend.Variable) {
	w.innerBuilder.AssertIsEqual(i1, i2)
}

func (w *WrappedBuilder[E]) AssertIsDifferent(i1, i2 frontend.Variable) {
	w.innerBuilder.AssertIsDifferent(i1, i2)
}

func (w *WrappedBuilder[E]) AssertIsBoolean(i1 frontend.Variable) {
	w.innerBuilder.AssertIsBoolean(i1)
}

func (w *WrappedBuilder[E]) AssertIsCrumb(i1 frontend.Variable) {
	w.innerBuilder.AssertIsCrumb(i1)
}

func (w *WrappedBuilder[E]) AssertIsLessOrEqual(v frontend.Variable, bound frontend.Variable) {
	w.innerBuilder.AssertIsLessOrEqual(v, bound)
}

func (w *WrappedBuilder[E]) Println(a ...frontend.Variable) {
	w.innerBuilder.Println(a...)
}

func (w *WrappedBuilder[E]) NewHint(f solver.Hint, nbOutputs int, inputs ...frontend.Variable) ([]frontend.Variable, error) {
	return w.innerBuilder.NewHint(f, nbOutputs, inputs...)
}

func (w *WrappedBuilder[E]) ConstantValue(v frontend.Variable) (*big.Int, bool) {
	return w.innerBuilder.ConstantValue(v)
}

func (w *WrappedBuilder[E]) AddBlueprint(b constraint.Blueprint) constraint.BlueprintID {
	return w.innerBuilder.AddBlueprint(b)
}

func (w *WrappedBuilder[E]) AddInstruction(bID constraint.BlueprintID, calldata []uint32) []uint32 {
	return w.innerBuilder.AddInstruction(bID, calldata)
}

func (w *WrappedBuilder[E]) MarkBoolean(v frontend.Variable) {
	w.innerBuilder.MarkBoolean(v)
}

func (w *WrappedBuilder[E]) IsBoolean(v frontend.Variable) bool {
	return w.innerBuilder.IsBoolean(v)
}

func (w *WrappedBuilder[E]) Field() *big.Int {
	return w.innerBuilder.Field()
}

func (w *WrappedBuilder[E]) FieldBitLen() int {
	return w.innerBuilder.FieldBitLen()
}

func (w *WrappedBuilder[E]) Defer(cb func(api frontend.API) error) {
	w.innerBuilder.Defer(cb)
}

func (w *WrappedBuilder[E]) InternalVariable(wireID uint32) frontend.Variable {
	return w.innerBuilder.InternalVariable(wireID)
}

func (w *WrappedBuilder[E]) ToCanonicalVariable(variable frontend.Variable) frontend.CanonicalVariable {
	return w.innerBuilder.ToCanonicalVariable(variable)
}

func (w *WrappedBuilder[E]) Compile() (constraint.ConstraintSystemGeneric[E], error) {
	return w.innerBuilder.Compile()
}

func (w *WrappedBuilder[E]) PublicVariable(info schema.LeafInfo) frontend.Variable {
	return w.innerBuilder.PublicVariable(info)
}

func (w *WrappedBuilder[E]) SecretVariable(info schema.LeafInfo) frontend.Variable {
	return w.innerBuilder.SecretVariable(info)
}
