import QtQuick
import QtQuick.Controls as QQC2
import org.kde.kirigami as Kirigami

Kirigami.ApplicationWindow {
    id: root

    title: "Preen"
    width: Kirigami.Units.gridUnit * 64
    height: Kirigami.Units.gridUnit * 42
    minimumWidth: Kirigami.Units.gridUnit * 36
    minimumHeight: Kirigami.Units.gridUnit * 26

    property string current: ""
    property Kirigami.Page busyPage: null   // a page that is removing or changing things; QML resets it to null if that page is destroyed
    property var cleanTotal: null           // { bytes, time } from the latest Clean dry run, shown on Overview
    property var cache: ({})                // key → page, created on first visit and kept, so results survive navigation

    // Pages that are not on screen live here, hidden. Kirigami reparents a page back to
    // its old parent when it leaves the page stack instead of destroying it.
    Item {
        id: pageStore
        visible: false
    }

    // After something was removed, sizes on the other pages are out of date: drop those
    // pages so they measure again when opened. Overview keeps its live history.
    function contentChanged() {
        cleanTotal = null
        for (const k in cache) {
            if (k !== "overview" && cache[k] && cache[k].parent === pageStore) {
                cache[k].destroy()
                delete cache[k]
            }
        }
    }

    // Pages call this while they apply changes, so navigation cannot cut a run short.
    function setBusy(page, on) {
        if (on)
            busyPage = page
        else if (busyPage === page)
            busyPage = null
    }

    // One entry per sidebar item. Scan pages share ScanPage.qml with different settings.
    readonly property var pages: ({
        overview: { url: "OverviewPage.qml", props: {} },
        clean: { url: "ScanPage.qml", props: {
            title: "Clean", command: "clean", applyText: "Clean",
            scanningText: "Measuring caches, logs and old packages…",
            emptyText: "Nothing to clean",
            heroCaption: "can be cleaned", stepText: "locations checked" } },
        uninstall: { url: "UninstallPage.qml", props: {} },
        disk: { url: "DiskPage.qml", props: {} },
        projects: { url: "ScanPage.qml", props: {
            title: "Projects", command: "purge", applyText: "Remove",
            scanningText: "Looking for build folders in your projects…",
            emptyText: "No build folders found",
            heroCaption: "of rebuildable build folders", folders: true, stepText: "steps" } },
        installers: { url: "ScanPage.qml", props: {
            title: "Installers", command: "installer", applyText: "Remove",
            scanningText: "Looking for installer files…",
            emptyText: "No installer files",
            emptyExplanation: "Checked Downloads and Desktop for .deb, .rpm, .AppImage, .iso, .run and similar files.",
            heroCaption: "of installer files" } },
        maintenance: { url: "ScanPage.qml", props: {
            title: "Maintenance", command: "optimize", applyText: "Run",
            scanningText: "Checking system health…",
            emptyText: "Nothing to do",
            heroCaption: "", countMode: true } },
        startup: { url: "StartupPage.qml", props: {} },
        history: { url: "HistoryPage.qml", props: {} }
    })

    function show(key) {
        if (busyPage) {
            showPassiveNotification(busyPage.title + " is still working. Wait for it to finish.")
            const keep = current // the drawer already toggled the clicked entry; put the highlight back
            current = ""
            current = keep
            return
        }
        key = pages[key] ? key : "overview"
        let page = cache[key]
        if (!page) {
            const c = Qt.createComponent(Qt.resolvedUrl(pages[key].url))
            page = c.createObject(pageStore, pages[key].props)
            if (!page) {
                console.warn(c.errorString())
                return
            }
            cache[key] = page
        } else if (page.phase === "done") {
            page.scan() // its receipt is spent; show what is there now
        }
        current = key
        pageStack.clear()
        pageStack.push(page)
    }

    // Ctrl+1 … Ctrl+9 open the sidebar pages in order.
    Instantiator {
        model: ["overview", "clean", "uninstall", "disk", "projects", "installers", "maintenance", "startup", "history"]
        delegate: Shortcut {
            required property int index
            required property string modelData
            sequence: "Ctrl+" + (index + 1)
            onActivated: root.show(modelData)
        }
    }

    pageStack.globalToolBar.style: Kirigami.ApplicationHeaderStyle.ToolBar
    pageStack.defaultColumnWidth: Kirigami.Units.gridUnit * 26

    globalDrawer: Kirigami.GlobalDrawer {
        title: "Preen"
        titleIcon: "qrc:/preen.svg"
        modal: !root.wideScreen
        handleVisible: modal
        width: Kirigami.Units.gridUnit * 12
        actions: [
            Kirigami.Action { text: "Overview"; icon.name: "speedometer-symbolic"; checkable: true; checked: root.current === "overview"; onTriggered: root.show("overview") },
            Kirigami.Action { text: "Clean"; icon.name: "edit-clear-all-symbolic"; checkable: true; checked: root.current === "clean"; onTriggered: root.show("clean") },
            Kirigami.Action { text: "Uninstall"; icon.name: "archive-remove-symbolic"; checkable: true; checked: root.current === "uninstall"; onTriggered: root.show("uninstall") },
            Kirigami.Action { text: "Disk"; icon.name: "drive-harddisk-symbolic"; checkable: true; checked: root.current === "disk"; onTriggered: root.show("disk") },
            Kirigami.Action { text: "Projects"; icon.name: "folder-development-symbolic"; checkable: true; checked: root.current === "projects"; onTriggered: root.show("projects") },
            Kirigami.Action { text: "Installers"; icon.name: "download-symbolic"; checkable: true; checked: root.current === "installers"; onTriggered: root.show("installers") },
            Kirigami.Action { text: "Maintenance"; icon.name: "tools-symbolic"; checkable: true; checked: root.current === "maintenance"; onTriggered: root.show("maintenance") },
            Kirigami.Action { text: "Startup"; icon.name: "media-playback-start"; checkable: true; checked: root.current === "startup"; onTriggered: root.show("startup") },
            Kirigami.Action { text: "History"; icon.name: "view-history"; checkable: true; checked: root.current === "history"; onTriggered: root.show("history") }
        ]
    }

    onClosing: (close) => {
        if (busyPage) {
            close.accepted = false
            quitPrompt.open()
        }
    }

    Kirigami.PromptDialog {
        id: quitPrompt
        title: "Quit while Preen is working?"
        subtitle: (root.busyPage ? root.busyPage.title : "A page") + " is still removing or changing things. Quitting now stops it partway; what is already done stays done."
        standardButtons: Kirigami.Dialog.NoButton
        customFooterActions: [
            Kirigami.Action {
                text: "Keep working"
                icon.name: "dialog-cancel"
                onTriggered: quitPrompt.close()
            },
            Kirigami.Action {
                text: "Quit anyway"
                icon.name: "application-exit"
                onTriggered: { root.busyPage = null; Qt.quit() }
            }
        ]
    }

    Component.onCompleted: show(startPage)
}
