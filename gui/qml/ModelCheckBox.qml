import QtQuick
import QtQuick.Controls as QQC2

// Shows `on` and never changes by itself, so the box cannot disagree with what will be removed.
// (A nextCheckState callback suppresses toggled(), which is why this uses clicked().)
QQC2.CheckBox {
    required property bool on
    signal flipped()

    checked: on
    nextCheckState: () => checkState
    onClicked: flipped()
}
