import QtQuick
import QtQuick.Controls as QQC2
import QtQuick.Layouts
import org.kde.kirigami as Kirigami
import Preen 1.0

// Apps and user services that start at login. A switch applies at once: turning
// something off is reversible and needs no password, so there is no review step.
Kirigami.ScrollablePage {
    id: page
    title: "Startup"

    property var entries: []
    property var collected: []
    property bool loading: true
    property string pending: ""   // id being switched

    function scan() {
        loading = true
        collected = []
        lister.run(["startup"])
    }

    Engine {
        id: lister
        onReceived: (e) => {
            if (e.type === "item")
                page.collected.push(e.item)
            else if (e.type === "done") {
                page.entries = page.collected
                page.loading = false
            }
        }
        onFinished: page.loading = false
    }

    Engine {
        id: toggler
        property bool failed: false
        onReceived: (e) => {
            if (e.type === "result" && e.status === "failed") {
                failed = true
                page.showPassiveNotification(e.message)
            }
        }
        onFinished: (code, error) => {
            if (code !== 0 && !failed && error)
                page.showPassiveNotification(error)
            failed = false
            page.pending = ""
            page.scan() // read back what the system now says
        }
    }

    Component.onCompleted: scan()

    actions: [
        Kirigami.Action {
            text: "Refresh"
            icon.name: "view-refresh"
            enabled: !page.loading && page.pending === ""
            onTriggered: page.scan()
        }
    ]

    ListView {
        id: list
        currentIndex: -1
        onCountChanged: currentIndex = -1
        model: page.entries
        section.property: "group"
        section.delegate: Kirigami.ListSectionHeader {
            required property string section
            width: ListView.view.width
            text: section === "Apps" ? "Apps" : "Your background services"
        }
        delegate: QQC2.ItemDelegate {
            id: row
            required property var modelData
            width: ListView.view.width
            onClicked: toggle.toggle()
            contentItem: RowLayout {
                spacing: Kirigami.Units.largeSpacing
                Kirigami.Icon {
                    source: row.modelData.icon || (row.modelData.group === "Apps" ? "application-x-executable" : "view-process-system")
                    fallback: "media-playback-start"
                    implicitWidth: Kirigami.Units.iconSizes.medium
                    implicitHeight: Kirigami.Units.iconSizes.medium
                }
                ColumnLayout {
                    spacing: 0
                    Layout.fillWidth: true
                    QQC2.Label { text: row.modelData.label; elide: Text.ElideRight; Layout.fillWidth: true }
                    QQC2.Label {
                        visible: text !== ""
                        text: row.modelData.note || ""
                        color: Kirigami.Theme.disabledTextColor
                        font: Kirigami.Theme.smallFont
                        elide: Text.ElideRight
                        Layout.fillWidth: true
                    }
                }
                QQC2.BusyIndicator {
                    visible: page.pending === row.modelData.id
                    running: visible
                    implicitWidth: Kirigami.Units.iconSizes.smallMedium
                    implicitHeight: implicitWidth
                }
                QQC2.Switch {
                    id: toggle
                    checked: row.modelData.selected
                    enabled: page.pending === "" && !page.loading
                    Accessible.name: (checked ? "Turn off " : "Turn on ") + row.modelData.label
                    onToggled: {
                        page.pending = row.modelData.id
                        toggler.run(["startup", checked ? "--enable" : "--disable", row.modelData.id])
                    }
                }
            }
        }
        Kirigami.PlaceholderMessage {
            anchors.centerIn: parent
            width: parent.width - Kirigami.Units.gridUnit * 4
            visible: list.count === 0
            icon.name: page.loading ? "" : "media-playback-start"
            text: page.loading ? "Reading startup apps…" : "Nothing starts at login"
            explanation: page.loading ? "" : "Apps you set to start when you sign in show up here. Parts of the desktop itself are not listed."
        }
    }
}
