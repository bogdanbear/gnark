package scs

import (
	"fmt"
	"github.com/consensys/gnark/constraint"
	"github.com/consensys/gnark/constraint/solver"
	"github.com/consensys/gnark/frontend"
	"github.com/consensys/gnark/frontend/cs"
	"github.com/consensys/gnark/frontend/internal/expr"
	"golang.org/x/crypto/sha3"
	"math/big"
)

// WrappedBuilder mimics the behaviour of the backend which has wide commitment
// and rangechecker capabilities. We don't have these in gnark yet, but we
// in principle allow other backends to implement them.
type WrappedBuilder[E constraint.Element] struct {
	innerBuilder builder[E]
	cs           constraint.ConstraintSystemGeneric[E]
}

// Add this method to WrappedBuilder
func (w *WrappedBuilder[E]) addPlonkConstraint(c sparseR1C[E], debugInfo ...constraint.DebugInfo) {
	w.innerBuilder.addPlonkConstraint(c, debugInfo...)
}

func (w *WrappedBuilder[E]) WideCommit(width int, toCommit ...frontend.Variable) (commitment []frontend.Variable, err error) {
	//res, err := w.Compiler().NewHint(mockedWideCommitHint, width, toCommit...)
	//return res, err
	commitments := w.cs.GetCommitments().(constraint.PlonkCommitments)
	v := filterConstants[E](toCommit) // TODO: @Tabaie Settle on a way to represent even constants; conventional hash?

	committed := make([]int, len(v))

	for i, vI := range v { // TODO @Tabaie Perf; If public, just hash it
		vINeg := w.innerBuilder.Neg(vI).(expr.Term[E])
		committed[i] = w.cs.GetNbConstraints()
		// a constraint to enforce consistency between the commitment and committed value
		// - v + comm(n) = 0

		w.addPlonkConstraint(sparseR1C[E]{xa: vINeg.VID, qL: vINeg.Coeff, commitment: constraint.COMMITTED})
	}

	inputs := make([]frontend.Variable, len(v)+1)
	inputs[0] = len(commitments) // commitment depth
	copy(inputs[1:], v)
	outs, err := w.innerBuilder.NewHint(cs.Bsb22CommitmentComputePlaceholder, 1, inputs...)
	if err != nil {
		return nil, err
	}

	commitmentVar := w.innerBuilder.Neg(outs[0]).(expr.Term[E])
	commitmentConstraintIndex := w.innerBuilder.cs.GetNbConstraints()
	// RHS will be provided by both prover and verifier independently, as for a public wire
	w.innerBuilder.addPlonkConstraint(sparseR1C[E]{xa: commitmentVar.VID, qL: commitmentVar.Coeff, commitment: constraint.COMMITMENT}) // value will be injected later

	return outs, w.innerBuilder.cs.AddCommitment(constraint.PlonkCommitment{
		CommitmentIndex: commitmentConstraintIndex,
		Committed:       committed,
	})

}

func (w *WrappedBuilder[E]) Compiler() frontend.Compiler {
	return w.Compiler()
}

func (w *WrappedBuilder[E]) Check(in frontend.Variable, width int) {
	_, err := w.Compiler().NewHint(mockedRangecheckHint, 1, width, in)
	if err != nil {
		panic(fmt.Sprintf("failed to check range: %v", err))
	}
}

func mockedWideCommitHint(m *big.Int, inputs []*big.Int, outputs []*big.Int) error {
	nb := (m.BitLen() + 7) / 8
	buf := make([]byte, nb)
	hasher := sha3.NewCShake128(nil, []byte("gnark test engine"))
	for _, in := range inputs {
		bs := in.FillBytes(buf)
		hasher.Write(bs)
	}
	for i := range len(outputs) {
		hasher.Read(buf)
		outputs[i].SetBytes(buf)
		outputs[i].Mod(outputs[i], m)
	}
	return nil
}

func mockedRangecheckHint(m *big.Int, inputs []*big.Int, outputs []*big.Int) error {
	// this mocked range check hint errors in case the input is not in the range.
	// it doesn't enforce in the proof system, but it is useful for testing and checking
	// consistency with the test engine
	if len(inputs) != 2 {
		return fmt.Errorf("expected 2 inputs, got %d", len(inputs))
	}
	width := inputs[0].Int64()
	val := inputs[1]
	if val.BitLen() > int(width) {
		return fmt.Errorf("value %s is not less than %d bits", val, width)
	}
	return nil
}

func init() {
	solver.RegisterHint(mockedWideCommitHint, mockedRangecheckHint)
}

func NewWrappedBuilder[E constraint.Element](inner builder[E]) *WrappedBuilder[E] {
	return &WrappedBuilder[E]{
		innerBuilder: inner,
		cs:           inner.cs,
	}
}
func InstantiateSCS() frontend.NewBuilderU32 {
	return func(field *big.Int, config frontend.CompileConfig) (frontend.Builder[constraint.U32], error) {
		b := newBuilder[constraint.U32](field, config)
		_, ok := any(b).(frontend.Builder[constraint.U32])
		if !ok {
			panic("Wrapped casting failed")
		}

		//bb, ok := any(b).(frontend.RequiredBuilderInterface)
		//if !ok {
		//	panic("our wrapped builder does not implement RequiredBuilderInterface")
		//}
		return &WrappedBuilder[constraint.U32]{
			innerBuilder: *b,
			cs:           b.cs,
		}, nil
	}
}

func (w *WrappedBuilder[E]) System() constraint.ConstraintSystemGeneric[E] {
	return w.innerBuilder.cs
}

//
//var x, _ frontend.RequiredBuilderInterface = NewBuilder()
