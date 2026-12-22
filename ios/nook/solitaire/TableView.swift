import SwiftUI

struct TableView: View {
    let model: SolitaireModel
    @State private var drag: Drag?

    private struct Drag {
        let lead: Card
        var by: CGSize

        func carries(_ card: Card) -> Bool { card.pile == lead.pile && card.index >= lead.index }
    }

    var body: some View {
        GeometryReader { space in
            let layout = Layout(size: space.size, fan: model.drawCount)
            ZStack {
                ForEach(Pile.all, id: \.self) { slot($0, layout) }
                ForEach(model.cards) { card in
                    view(card, layout)
                }
            }
        }
    }

    private func view(_ card: Card, _ layout: Layout) -> some View {
        let carried = drag?.carries(card) ?? false
        let by = carried ? drag?.by ?? .zero : .zero
        let at = layout.centre(card)
        return CardView(id: card.id, faceUp: card.faceUp, width: layout.width)
            .shadow(color: .black.opacity(carried ? 0.2 : 0), radius: 6, y: 3)
            .onTapGesture { withAnimation(.snappy(duration: 0.25)) { model.tap(card) } }
            .gesture(dragging(card, layout), isEnabled: card.movable && !model.won)
            .accessibilityAddTraits(.isButton)
            .accessibilityHidden(!card.faceUp && card.fromTop > 1)
            .position(x: at.x + by.width, y: at.y + by.height)
            .zIndex(Double(card.index) + (carried ? 100 : 0))
    }

    private func dragging(_ card: Card, _ layout: Layout) -> some Gesture {
        DragGesture(minimumDistance: 6, coordinateSpace: .global)
            .onChanged { drag = Drag(lead: card, by: $0.translation) }
            .onEnded { end in
                let from = layout.centre(card)
                let drop = CGPoint(
                    x: from.x + end.translation.width, y: from.y + end.translation.height)
                withAnimation(.snappy(duration: 0.25)) {
                    if let pile = layout.piles(near: drop).first(where: {
                        model.canMove(card, to: $0)
                    }) {
                        model.move(card, to: pile)
                    }
                    drag = nil
                }
            }
    }

    @ViewBuilder
    private func slot(_ pile: Int, _ layout: Layout) -> some View {
        if pile != Pile.waste {
            RoundedRectangle(cornerRadius: layout.width * 0.14)
                .strokeBorder(.primary.opacity(0.12), lineWidth: 1)
                .overlay {
                    if Pile.foundations.contains(pile) {
                        Image(systemName: "suit.\(CardView.suits[pile - 2]).fill")
                            .font(.system(size: layout.width * 0.4))
                            .foregroundStyle(.primary.opacity(0.12))
                    } else if pile == Pile.stock {
                        Image(systemName: "arrow.counterclockwise")
                            .font(.system(size: layout.width * 0.35))
                            .foregroundStyle(.primary.opacity(0.3))
                    }
                }
                .contentShape(Rectangle())
                .frame(width: layout.width, height: layout.height)
                .onTapGesture {
                    if pile == Pile.stock {
                        withAnimation(.snappy(duration: 0.25)) { model.draw() }
                    }
                }
                .accessibilityLabel(pile == Pile.stock ? "turn the waste over" : "empty space")
                .accessibilityHidden(pile != Pile.stock)
                .position(layout.slot(pile))
        }
    }
}

private struct Layout {
    let size: CGSize
    /// How many waste cards show.
    let fan: Int

    private let gap: CGFloat = 6
    var width: CGFloat { (size.width - 6 * gap) / 7 }
    var height: CGFloat { width * CardView.shape }
    private var columnsTop: CGFloat { height + 20 }

    func slot(_ pile: Int) -> CGPoint {
        let (column, top): (Int, CGFloat) =
            switch pile {
            case Pile.stock: (6, 0)
            case Pile.waste: (5, 0)
            case Pile.foundations: (pile - 2, 0)
            default: (pile - 6, columnsTop)
            }
        return CGPoint(
            x: CGFloat(column) * (width + gap) + width / 2,
            y: top + height / 2
        )
    }

    func centre(_ card: Card) -> CGPoint {
        var at = slot(card.pile)
        if card.pile == Pile.waste {
            let showing = min(fan, card.count)
            let place = max(card.index - (card.count - showing), 0)
            at.x -= CGFloat(showing - 1 - place) * width * 0.42
        } else if Pile.columns.contains(card.pile) {
            let down = height * 0.13
            let up = height * 0.32
            let full = CGFloat(card.down) * down + CGFloat(max(card.count - card.down - 1, 0)) * up
            let squeeze = min(1, (size.height - columnsTop - height) / max(full, 1))
            at.y +=
                squeeze
                * (CGFloat(min(card.index, card.down)) * down
                    + CGFloat(max(card.index - card.down, 0)) * up)
        }
        return at
    }

    /// The piles a card dropped at a point could be meant for, nearest first.
    func piles(near point: CGPoint) -> [Int] {
        // A card goes to only one foundation, so anywhere along the top counts.
        if point.y < columnsTop { return Array(Pile.foundations) + near(point) }
        return near(point)
    }

    private func near(_ point: CGPoint) -> [Int] {
        Pile.columns
            .filter { abs(slot($0).x - point.x) < width }
            .sorted { abs(slot($0).x - point.x) < abs(slot($1).x - point.x) }
    }
}
