import QtQuick
import QtTest

// A name or a label is text wherever it is shown: dialog titles, tooltips
// and confirmations included.
Item {
    id: root
    width: 800
    height: 700

    TestCase {
        name: "PlainText"
        when: windowShown

        readonly property string markup: "<b>x" // no "/": an ISO file name too

        // Every text carrying the markup, in items, popups and headers.
        function shown(object, seen, found) {
            if (!object || seen.indexOf(object) !== -1)
                return found
            seen.push(object)
            if (object.textFormat !== undefined && typeof object.text === "string" && object.text.indexOf(markup) !== -1)
                found.push(object)
            const kids = [].concat(object.data ? Array.from(object.data) : [],
                                   object.children ? Array.from(object.children) : [],
                                   [object.contentItem, object.header])
            for (const kid of kids)
                shown(kid, seen, found)
            return found
        }

        function check(file, properties, atLeast, prepare) {
            const component = Qt.createComponent("qrc:/" + file)
            compare(component.status, Component.Ready, component.errorString())
            const object = component.createObject(root, properties)
            if (object.open)
                object.open()
            if (prepare)
                prepare(object)
            wait(50)
            const found = shown(object, [], [])
            verify(found.length >= atLeast, file + " shows the name " + found.length + " times")
            for (const item of found)
                compare(item.textFormat, Text.PlainText, file + ": " + item.text)
            object.destroy()
        }

        function test_namesAreNeverMarkup_data() {
            const machine = { name: markup, kind: "machine", status: "stopped",
                              image: "/isos/" + markup + ".iso", settings: { snapshot_limit: 1 },
                              snapshots: [{ id: "a-1", label: markup, created_at: "2026-09-29T10:00:00Z" }] }
            const running = Object.assign({}, machine, { status: "running" })
            // atLeast: every place that shows it, so one can't drop out unseen.
            return [
                { tag: "clone", file: "CloneDialog.qml", env: machine, atLeast: 3 },
                { tag: "apps", file: "AppsDialog.qml", env: { name: markup, kind: "box" }, atLeast: 1 },
                { tag: "settings", file: "SettingsDialog.qml", env: machine, atLeast: 2 },
                { tag: "snapshots", file: "SnapshotsDialog.qml", env: machine, atLeast: 4, click: ["goToButton"] },
                { tag: "running snapshots", file: "SnapshotsDialog.qml", env: running, atLeast: 4 },
                { tag: "card", file: "EnvironmentCard.qml", env: machine, atLeast: 4 },
            ]
        }

        function test_namesAreNeverMarkup(row) {
            check(row.file, { environment: row.env }, row.atLeast, object => {
                for (const name of row.click || []) {
                    let button = null
                    tryVerify(() => (button = findChild(object.contentItem, name)) !== null)
                    button.clicked()
                }
            })
        }
    }
}
