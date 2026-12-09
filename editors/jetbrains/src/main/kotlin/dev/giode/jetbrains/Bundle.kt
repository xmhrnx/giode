package dev.giode.jetbrains

import com.intellij.openapi.application.PathManager
import org.jetbrains.plugins.textmate.api.TextMateBundleProvider
import org.jetbrains.plugins.textmate.api.TextMateBundleProvider.PluginBundle
import java.nio.file.Files
import java.nio.file.Path

/**
 * Highlights .gox files with the gox TextMate grammar. TextMate reads bundles
 * from folders, so the one in the plugin's jar is copied to the IDE's system
 * folder.
 */
class GoxBundleProvider : TextMateBundleProvider {
    override fun getBundles(): List<PluginBundle> {
        val dir = PathManager.getSystemDir().resolve("giode/textmate/gox")
        for (name in FILES) {
            val bytes = javaClass.getResourceAsStream("/bundles/gox/$name")?.use { it.readBytes() }
                ?: return emptyList()
            write(dir.resolve(name), bytes)
        }
        return listOf(PluginBundle("Gox", dir))
    }

    private fun write(file: Path, bytes: ByteArray) {
        if (Files.isRegularFile(file) && Files.readAllBytes(file).contentEquals(bytes)) return
        Files.createDirectories(file.parent)
        Files.write(file, bytes)
    }

    private companion object {
        val FILES = listOf("package.json", "language-configuration.json", "syntaxes/gox.tmLanguage.json")
    }
}
