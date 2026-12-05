import QtQuick
import QtQuick.Controls
import QtQuick.Controls.Material

// The header of a dialog whose title carries a name: Material's own header
// lets Qt read markup in it.
Label {
    required property Dialog dialog
    text: dialog.title
    textFormat: Text.PlainText
    visible: dialog.title !== ""
    elide: Label.ElideRight
    padding: 24
    bottomPadding: 0
    // Qt 6.4 has no dialog title size of its own.
    font.pixelSize: Material.dialogTitleFontPixelSize || 16
    // Material's header paints its own background, rounded at the top only.
    background: Item {
        clip: true
        Rectangle {
            width: parent.width
            height: parent.height + radius
            radius: dialog.background.radius || 2
            color: dialog.Material.dialogColor
        }
    }
}
