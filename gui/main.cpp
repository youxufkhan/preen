#include "engine.h"

#include <QApplication>
#include <QFile>
#include <QFileInfo>
#include <QIcon>
#include <QJsonDocument>
#include <QJsonObject>
#include <QQmlApplicationEngine>
#include <QQmlContext>
#include <QQuickStyle>
#include <QQuickWindow>
#include <QStandardPaths>
#include <QTimer>

#include <QSettings>
#include <vector>
#include <algorithm>
#include <cstdio>
#include <cstdlib>
#include <filesystem>
#include <unistd.h>

// The engine binary is installed next to preen-gui; fall back to $PATH.
static QString siblingPath()
{
    return QFileInfo(QStringLiteral("/proc/self/exe")).canonicalPath() + QStringLiteral("/preen");
}

static QString preenPath()
{
    const QString local = siblingPath();
    if (QFileInfo(local).isExecutable())
        return local;
    const QString found = QStandardPaths::findExecutable(QStringLiteral("preen"));
    return found.isEmpty() ? QStringLiteral("preen") : found;
}

// The argv prefix that starts the engine. Inside a Flatpak it has to see the real system, so it
// runs on the host from the app's own install folder, never inside the sandbox, where it would
// scan the runtime's files. --watch-bus stops the host engine if flatpak-spawn is killed.
// With a --user install that binary is the user's own, so the engine refuses admin actions (helper.go).
static QStringList engineCommand()
{
    const QString info = QStringLiteral("/.flatpak-info");
    if (!QFileInfo::exists(info))
        return {preenPath()};
    const QString app = QSettings(info, QSettings::IniFormat).value(QStringLiteral("Instance/app-path")).toString();
    if (app.isEmpty())
        return {QStringLiteral("preen-not-found")}; // never fall back to whatever "preen" the host has
    return {QStringLiteral("flatpak-spawn"), QStringLiteral("--host"), QStringLiteral("--watch-bus"), app + QStringLiteral("/bin/preen")};
}

Engine::Engine(QObject *parent)
    : QObject(parent)
{
}

Engine::~Engine()
{
    cancel();
}

bool Engine::running() const
{
    return m_proc != nullptr;
}

void Engine::run(const QStringList &args)
{
    cancel();
    m_out.clear();
    m_err.clear();
    auto *p = new QProcess(this);
    m_proc = p;

    QStringList full = args;
    full.insert(args.isEmpty() ? 0 : 1, QStringLiteral("--json")); // flags go before positional arguments

    connect(p, &QProcess::readyReadStandardOutput, this, [this, p] {
        m_out += p->readAllStandardOutput();
        qsizetype nl;
        while ((nl = m_out.indexOf('\n')) >= 0) {
            const QJsonDocument doc = QJsonDocument::fromJson(m_out.left(nl));
            m_out.remove(0, nl + 1);
            if (doc.isObject())
                Q_EMIT received(doc.object().toVariantMap());
        }
    });
    connect(p, &QProcess::readyReadStandardError, this, [this, p] {
        m_err += p->readAllStandardError();
    });
    connect(p, &QProcess::finished, this, [this, p](int code, QProcess::ExitStatus status) {
        const QString err = QString::fromUtf8(m_err).trimmed().section(QLatin1Char('\n'), -1).remove(QStringLiteral("preen: "));
        m_proc = nullptr;
        p->deleteLater();
        Q_EMIT runningChanged();
        Q_EMIT finished(status == QProcess::NormalExit ? code : -1, err);
    });
    connect(p, &QProcess::errorOccurred, this, [this, p](QProcess::ProcessError e) {
        if (e != QProcess::FailedToStart)
            return;
        m_proc = nullptr;
        p->deleteLater();
        Q_EMIT runningChanged();
        Q_EMIT finished(-1, QStringLiteral("Could not start the preen engine (%1)").arg(engineCommand().join(QLatin1Char(' '))));
    });
    QStringList command = engineCommand();
    const QString program = command.takeFirst();
    p->start(program, command + full);
    Q_EMIT runningChanged();
}

void Engine::cancel()
{
    if (!m_proc)
        return;
    QProcess *p = m_proc;
    m_proc = nullptr;
    p->disconnect(this);
    p->terminate();
    if (!p->waitForFinished(1500))
        p->kill();
    p->deleteLater();
    Q_EMIT runningChanged();
}

int main(int argc, char *argv[])
{
    // One entry point for the AppImage: `preen-gui clean --dry-run`, and the root helper, run the engine.
    // Run as `preen` (the installer's symlink to the AppImage), every invocation is an engine one.
    // The AppImage runtime passes the name it was started with in ARGV0; argv[0] is its own launcher.
    const char *startedAs = std::getenv("ARGV0");
    const bool asEngine = startedAs && std::filesystem::path(startedAs).filename() == "preen";
    if (asEngine || (argc > 1 && argv[1][0] != '-')) {
        std::vector<QByteArray> command;
        // Never search $PATH here: in the AppImage, "preen" there is the AppImage itself and would loop.
        const bool flatpak = QFile::exists(QStringLiteral("/.flatpak-info"));
        for (const QString &part : flatpak ? engineCommand() : QStringList{siblingPath()})
            command.push_back(QFile::encodeName(part));
        std::vector<char *> full;
        for (QByteArray &part : command)
            full.push_back(part.data());
        full.insert(full.end(), argv + 1, argv + argc + 1); // includes the closing null
        execvp(full[0], full.data());
        perror(full[0]);
        return 127;
    }

    QApplication app(argc, argv); // QApplication, not QGuiApplication: the KDE desktop style draws with QStyle
    app.setApplicationName(QStringLiteral("preen"));
    app.setApplicationDisplayName(QStringLiteral("Preen"));
    app.setDesktopFileName(qEnvironmentVariable("FLATPAK_ID", QStringLiteral("preen")));
    app.setApplicationVersion(QStringLiteral(PREEN_VERSION));
    app.setWindowIcon(QIcon::fromTheme(QStringLiteral("preen"), QIcon(QStringLiteral(":/preen.svg"))));
    // Icon themes without KDE's names (Adwaita, Yaru) or no theme at all: use the bundled Breeze copies.
    QIcon::setFallbackSearchPaths(QIcon::fallbackSearchPaths() << QStringLiteral(":/icons"));

    qmlRegisterType<Engine>("Preen", 1, 0, "Engine");
    QQmlApplicationEngine qml;
    // The Plasma style is a separate, optional package (qqc2-desktop-style); without it, use Fusion.
    if (qEnvironmentVariableIsEmpty("QT_QUICK_CONTROLS_STYLE")) {
        const QStringList paths = qml.importPathList();
        const bool kde = std::any_of(paths.cbegin(), paths.cend(), [](const QString &p) { return QFile::exists(p + QStringLiteral("/org/kde/desktop/qmldir")); });
        QQuickStyle::setStyle(kde ? QStringLiteral("org.kde.desktop") : QStringLiteral("Fusion"));
    }
    qml.rootContext()->setContextProperty(QStringLiteral("startPage"), qEnvironmentVariable("PREEN_PAGE", QStringLiteral("overview")));
    qml.load(QUrl(QStringLiteral("qrc:/qml/Main.qml")));
    if (qml.rootObjects().isEmpty())
        return 1;

    // Development aid: PREEN_SCREENSHOT=out.png renders the window after a delay and exits.
    const QString shot = qEnvironmentVariable("PREEN_SCREENSHOT");
    if (!shot.isEmpty()) {
        auto *win = qobject_cast<QQuickWindow *>(qml.rootObjects().constFirst());
        const int delay = qEnvironmentVariableIsSet("PREEN_SCREENSHOT_DELAY") ? qEnvironmentVariableIntValue("PREEN_SCREENSHOT_DELAY") : 5000;
        QTimer::singleShot(delay, &app, [win, shot] {
            win->grabWindow().save(shot);
            QCoreApplication::quit();
        });
    }
    return app.exec();
}
