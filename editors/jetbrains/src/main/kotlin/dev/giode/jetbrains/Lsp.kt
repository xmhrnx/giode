package dev.giode.jetbrains

import com.intellij.execution.configurations.GeneralCommandLine
import com.intellij.openapi.project.Project
import com.intellij.openapi.util.SystemInfo
import com.intellij.openapi.vfs.VirtualFile
import com.intellij.platform.lsp.api.LspServer
import com.intellij.platform.lsp.api.LspServerSupportProvider
import com.intellij.platform.lsp.api.ProjectWideLspServerDescriptor
import com.intellij.platform.lsp.api.lsWidget.LspServerWidgetItem
import com.intellij.util.EnvironmentUtil
import java.io.File

fun isGox(file: VirtualFile): Boolean = file.extension.equals("gox", ignoreCase = true)

/** Starts the Giode language server (giode lsp) when a .gox file opens. */
class GiodeLspServerSupportProvider : LspServerSupportProvider {
    override fun fileOpened(
        project: Project,
        file: VirtualFile,
        serverStarter: LspServerSupportProvider.LspServerStarter,
    ) {
        if (isGox(file)) serverStarter.ensureServerStarted(GiodeLspServerDescriptor(project))
    }

    override fun createLspServerWidgetItem(lspServer: LspServer, currentFile: VirtualFile?) =
        LspServerWidgetItem(lspServer, currentFile, GiodeIcons.FILE, GiodeConfigurable::class.java)
}

class GiodeLspServerDescriptor(project: Project) : ProjectWideLspServerDescriptor(project, "Giode") {
    override fun isSupportedFile(file: VirtualFile) = isGox(file)

    override fun getLanguageId(file: VirtualFile) = "gox"

    override fun createCommandLine(): GeneralCommandLine {
        val settings = GiodeSettings.getInstance().state
        return GeneralCommandLine(findGiode(settings.path ?: ""), "lsp")
            .withEnvironment(EnvironmentUtil.getEnvironmentMap())
            .withWorkDirectory(project.basePath)
    }

    override fun createInitializationOptions(): Any {
        val settings = GiodeSettings.getInstance().state
        return mapOf("gopls" to settings.gopls, "generateOnSave" to settings.generateOnSave)
    }
}

/**
 * Finds the Giode CLI: the path in the settings, the shell's PATH (an IDE
 * started from the desktop has a shorter one), or where the install scripts
 * and go install put it.
 */
fun findGiode(setting: String): String {
    val path = setting.trim()
    if (path.isNotEmpty() && path != "giode") return path
    val exe = if (SystemInfo.isWindows) "giode.exe" else "giode"
    val env = EnvironmentUtil.getEnvironmentMap()
    val home = System.getProperty("user.home")
    val dirs = buildList {
        (env["PATH"] ?: env["Path"])?.split(File.pathSeparator)?.filter { it.isNotEmpty() }?.let { addAll(it) }
        env["GIODE_INSTALL_DIR"]?.let { add(it) }
        env["LOCALAPPDATA"]?.let { add("$it\\Programs\\giode") }
        add("/usr/local/bin")
        add("$home/.local/bin")
        env["GOBIN"]?.let { add(it) }
        (env["GOPATH"]?.split(File.pathSeparator) ?: listOf("$home/go")).forEach { add("$it/bin") }
    }
    return dirs.map { File(it, exe) }.firstOrNull { it.canExecute() }?.path ?: exe
}
