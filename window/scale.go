package window

import "github.com/lunguini/flatte/flatui/layout"

// scaleStart is the first column of line y that op scales.
func scaleStart(op layout.CellsOp, y int, cell layout.CellSize) int {
	for x := range op.Cols {
		if _, s := op.Cell(x, y, cell); s != 1 {
			return x
		}
	}
	return op.Cols
}
