import QtQuick
import QtQuick.Controls
import QtQuick.Controls.Material

// A tooltip for text carrying a name, which the shared attached ToolTip
// would let Qt read as markup.
ToolTip {
    id: tip
    contentItem: Text {
        text: tip.text
        textFormat: Text.PlainText
        font: tip.font
        wrapMode: Text.Wrap
        color: tip.Material.foreground
    }
}
