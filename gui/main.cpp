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

#include <algorithm>
#include <cstdio>
#include <cstdlib>
#include <filesystem>
#include <unistd.h>

// The engine binary is installed next to preen-gui; fall back to $PATH.
static QString preenPath()
{
    const QString local = QCoreApplication::applicationDirPath() + QStringLiteral("/preen");
    if (QFileInfo(local).isExecutable())
        return local;
    const QString found = QStandardPaths::findExecutable(QStringLiteral("preen"));
    return found.isEmpty() ? QStringLiteral("preen") : found;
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
        Q_EMIT finished(-1, QStringLiteral("Could not start the preen engine (%1)").arg(preenPath()));
    });
    p->start(preenPath(), full);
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
        const std::string engine = (std::filesystem::read_symlink("/proc/self/exe").parent_path() / "preen").string();
        argv[0] = const_cast<char *>(engine.c_str());
        execv(engine.c_str(), argv);
        perror(engine.c_str());
        return 127;
    }

    QApplication app(argc, argv); // QApplication, not QGuiApplication: the KDE desktop style draws with QStyle
    app.setApplicationName(QStringLiteral("preen"));
    app.setApplicationDisplayName(QStringLiteral("Preen"));
    app.setDesktopFileName(QStringLiteral("preen"));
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
