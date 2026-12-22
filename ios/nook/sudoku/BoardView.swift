import SwiftUI

struct BoardView: View {
    let model: SudokuModel

    var body: some View {
        Grid(horizontalSpacing: 0, verticalSpacing: 0) {
            ForEach(0..<9, id: \.self) { row in
                GridRow {
                    ForEach(model.cells[row * 9..<row * 9 + 9]) { cell in
                        Button {
                            model.selected = cell.id
                        } label: {
                            CellView(cell: cell, shade: shade(cell))
                        }
                        .buttonStyle(.plain)
                        .disabled(model.solved)
                        .accessibilityLabel(label(cell))
                        .accessibilityAddTraits(model.selected == cell.id ? .isSelected : [])
                    }
                }
            }
        }
        .overlay { BoardLines(every: 1).stroke(.primary.opacity(0.15), lineWidth: 0.5) }
        .overlay { BoardLines(every: 3).stroke(.primary.opacity(0.7), lineWidth: 1.5) }
        .aspectRatio(1, contentMode: .fit)
    }

    private func shade(_ cell: Cell) -> Double {
        guard let selected = model.selectedCell else { return 0 }
        if cell.id == selected.id { return 0.22 }
        if cell.digit != 0 && cell.digit == selected.digit { return 0.14 }
        return cell.shares(with: selected) ? 0.05 : 0
    }

    private func label(_ cell: Cell) -> String {
        var parts = ["row \(cell.row + 1), column \(cell.column + 1)"]
        if cell.digit != 0 {
            parts.append("\(cell.digit)")
        } else if cell.notes.isEmpty {
            parts.append("empty")
        } else {
            parts.append("notes " + cell.notes.map(String.init).joined(separator: " "))
        }
        if cell.given { parts.append("given") }
        if cell.conflict { parts.append("conflict") }
        return parts.joined(separator: ", ")
    }
}

private struct CellView: View {
    let cell: Cell
    let shade: Double

    var body: some View {
        GeometryReader { space in
            ZStack {
                Color.primary.opacity(shade)
                if cell.digit != 0 {
                    Text(String(cell.digit))
                        .font(
                            .system(
                                size: space.size.width * 0.6,
                                weight: cell.given ? .medium : .light,
                                design: .rounded
                            )
                        )
                        .foregroundStyle(
                            cell.conflict ? Color.red : cell.given ? .primary : .accentColor
                        )
                } else {
                    notes(size: space.size.width)
                }
            }
        }
        .contentShape(Rectangle())
    }

    private func notes(size: CGFloat) -> some View {
        Grid(horizontalSpacing: 0, verticalSpacing: 0) {
            ForEach(0..<3, id: \.self) { row in
                GridRow {
                    ForEach(row * 3 + 1..<row * 3 + 4, id: \.self) { digit in
                        Text(String(digit))
                            .font(.system(size: size * 0.24, design: .rounded))
                            .foregroundStyle(.secondary)
                            .opacity(cell.notes.contains(digit) ? 1 : 0)
                            .frame(maxWidth: .infinity, maxHeight: .infinity)
                    }
                }
            }
        }
        .padding(size * 0.05)
    }
}

private struct BoardLines: Shape {
    let every: Int

    func path(in rect: CGRect) -> Path {
        var path = Path()
        for line in stride(from: 0, through: 9, by: every) {
            let x = rect.minX + rect.width * CGFloat(line) / 9
            let y = rect.minY + rect.height * CGFloat(line) / 9
            path.move(to: CGPoint(x: x, y: rect.minY))
            path.addLine(to: CGPoint(x: x, y: rect.maxY))
            path.move(to: CGPoint(x: rect.minX, y: y))
            path.addLine(to: CGPoint(x: rect.maxX, y: y))
        }
        return path
    }
}
