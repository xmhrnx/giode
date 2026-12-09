package dev.giode.jetbrains

import com.intellij.openapi.components.BaseState
import com.intellij.openapi.components.Service
import com.intellij.openapi.components.SimplePersistentStateComponent
import com.intellij.openapi.components.State
import com.intellij.openapi.components.Storage
import com.intellij.openapi.components.service
import com.intellij.openapi.options.BoundConfigurable
import com.intellij.openapi.project.ProjectManager
import com.intellij.openapi.util.IconLoader
import com.intellij.platform.lsp.api.LspServerManager
import com.intellij.ui.dsl.builder.AlignX
import com.intellij.ui.dsl.builder.bindSelected
import com.intellij.ui.dsl.builder.bindText
import com.intellij.ui.dsl.builder.panel

object GiodeIcons {
    @JvmField
    val FILE = IconLoader.getIcon("/icons/gox.svg", GiodeIcons::class.java)
}

class GiodeState : BaseState() {
    /** The Giode CLI; empty or "giode" finds it. */
    var path by string("")

    /** The gopls for the Go in .gox files; empty finds it, "off" runs none. */
    var gopls by string("")

    /** Writes view_gox.go when view.gox is saved without mistakes. */
    var generateOnSave by property(true)
}

@Service(Service.Level.APP)
@State(name = "Giode", storages = [Storage("giode.xml")])
class GiodeSettings : SimplePersistentStateComponent<GiodeState>(GiodeState()) {
    companion object {
        fun getInstance(): GiodeSettings = service()
    }
}

/** Settings | Languages & Frameworks | Giode. */
class GiodeConfigurable : BoundConfigurable("Giode") {
    private val state get() = GiodeSettings.getInstance().state

    override fun createPanel() = panel {
        row("Giode CLI:") {
            textField()
                .bindText({ state.path ?: "" }, { state.path = it })
                .align(AlignX.FILL)
                .comment("Runs the language server (giode lsp). Empty finds it on PATH or where the installer puts it.")
        }
        row("gopls:") {
            textField()
                .bindText({ state.gopls ?: "" }, { state.gopls = it })
                .align(AlignX.FILL)
                .comment("Answers for the Go in .gox files. Empty finds it on PATH or in GOPATH/bin; <code>off</code> runs none.")
        }
        row {
            checkBox("Generate on save")
                .bindSelected({ state.generateOnSave }, { state.generateOnSave = it })
                .comment("Writes view_gox.go when view.gox is saved without mistakes, so the rest of the package sees it.")
        }
    }

    override fun apply() {
        super.apply()
        for (project in ProjectManager.getInstance().openProjects) {
            LspServerManager.getInstance(project)
                .stopAndRestartIfNeeded(GiodeLspServerSupportProvider::class.java)
        }
    }
}
