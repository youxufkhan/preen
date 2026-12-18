import QtQuick
import QtQuick.Controls as QQC2
import org.kde.kirigami as Kirigami
import "Format.js" as Format

// What fills a folder, as one picture: each tile's area is its size. The largest
// 30 entries get a tile; the rest share one "Other" tile. Larger tiles are a
// stronger tone of the accent colour.
Item {
    id: map

    property var entries: []          // sorted largest first: { name, path, bytes, is_dir }
    signal activated(var entry)

    readonly property var shown: {
        const top = entries.slice(0, 30)
        const rest = entries.slice(30).reduce((s, e) => s + e.bytes, 0)
        if (rest > 0)
            top.push({ name: "Other (" + (entries.length - 30) + ")", bytes: rest, other: true })
        return top
    }
    readonly property var tiles: Format.squarify(shown.map(e => e.bytes), 0, 0, width, height)
    readonly property real total: shown.reduce((s, e) => s + e.bytes, 0)

    Repeater {
        model: map.tiles
        delegate: Rectangle {
            id: tile
            required property var modelData
            readonly property var entry: map.shown[modelData.i]
            readonly property real share: map.total > 0 ? entry.bytes / map.total : 0
            x: modelData.x
            y: modelData.y
            width: modelData.w
            height: modelData.h
            border.width: 1
            border.color: Kirigami.Theme.backgroundColor
            color: entry.other ? Qt.rgba(Kirigami.Theme.textColor.r, Kirigami.Theme.textColor.g, Kirigami.Theme.textColor.b, 0.08)
                 : Qt.rgba(Kirigami.Theme.highlightColor.r, Kirigami.Theme.highlightColor.g, Kirigami.Theme.highlightColor.b,
                           0.25 + 0.6 * Math.sqrt(share) + (hover.hovered ? 0.1 : 0))

            HoverHandler { id: hover; cursorShape: tile.entry.is_dir ? Qt.PointingHandCursor : Qt.ArrowCursor }
            TapHandler { onTapped: if (!tile.entry.other) map.activated(tile.entry) }
            QQC2.ToolTip.visible: hover.hovered
            QQC2.ToolTip.delay: Kirigami.Units.toolTipDelay
            QQC2.ToolTip.text: tile.entry.name + " · " + Format.bytes(tile.entry.bytes)

            Column {
                anchors.fill: parent
                anchors.margins: Kirigami.Units.smallSpacing
                visible: tile.width > Kirigami.Units.gridUnit * 4 && tile.height > Kirigami.Units.gridUnit * 2
                clip: true
                QQC2.Label {
                    width: parent.width
                    text: tile.entry.name
                    elide: Text.ElideMiddle
                    color: tile.share > 0.15 ? Kirigami.Theme.highlightedTextColor : Kirigami.Theme.textColor
                }
                QQC2.Label {
                    width: parent.width
                    text: Format.bytes(tile.entry.bytes)
                    font.pointSize: Kirigami.Theme.smallFont.pointSize
                    font.features: { "tnum": 1 }
                    opacity: 0.8
                    color: tile.share > 0.15 ? Kirigami.Theme.highlightedTextColor : Kirigami.Theme.textColor
                }
            }
        }
    }
}
