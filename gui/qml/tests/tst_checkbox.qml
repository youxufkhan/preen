import QtQuick
import QtTest
import ".."

// A click or Space on the box must change the model, and the box must always show the model.
Item {
    width: 200; height: 60
    property bool selected: true
    property bool refuse: false
    ModelCheckBox {
        id: box
        on: parent.selected
        onFlipped: if (!parent.refuse) parent.selected = !parent.selected
    }
    TestCase {
        name: "ModelCheckBox"
        when: windowShown
        function init() { parent.selected = true; parent.refuse = false }
        function press(key) {
            if (key) { box.forceActiveFocus(); keyClick(Qt.Key_Space) } else mouseClick(box, 10, box.height / 2)
        }
        function test_toggle_data() { return [{ tag: "mouse", key: false }, { tag: "space", key: true }] }
        function test_toggle(d) {
            for (const want of [false, true, false]) {
                press(d.key)
                compare(parent.selected, want)
                compare(box.checked, want)
            }
        }
        function test_refused() {
            parent.selected = false
            parent.refuse = true
            press(false)
            compare(box.checked, false)
        }
    }
}
