package dev.giode.jetbrains

import com.intellij.openapi.fileEditor.FileDocumentManager
import com.intellij.openapi.editor.highlighter.EditorHighlighterFactory
import com.intellij.testFramework.fixtures.BasePlatformTestCase
import org.jetbrains.plugins.textmate.TextMateService

class GoxTest : BasePlatformTestCase() {
    private val src = """
        package main

        func view(n int, rows []giode.Element) giode.Element {
        	cards := []giode.Element{<text>One</text>}
        	return <column style={{Gap: 8}}>
        		<text style={{FontSize: 20}}>Count: {n}</text>
        		{rows...}
        		<visible if={n > 0}><text>Some</text></visible>
        	</column>
        }
    """.trimIndent()

    override fun setUp() {
        super.setUp()
        TextMateService.getInstance().reloadEnabledBundles()
    }

    /** The scopes TextMate gives each token, as "text scope" lines. */
    private fun tokens(): List<Pair<String, String>> {
        val file = myFixture.configureByText("view.gox", src).virtualFile
        val highlighter = EditorHighlighterFactory.getInstance().createEditorHighlighter(project, file)
        highlighter.setText(FileDocumentManager.getInstance().getDocument(file)!!.text)
        val out = mutableListOf<Pair<String, String>>()
        val it = highlighter.createIterator(0)
        while (!it.atEnd()) {
            out += src.substring(it.start, it.end) to it.tokenType.toString()
            it.advance()
        }
        return out
    }

    /** Checks the [nth] token whose text is [text] has a scope containing [scope]. */
    private fun assertScope(tokens: List<Pair<String, String>>, text: String, scope: String, nth: Int = 0) {
        val got = tokens.filter { it.first.trim() == text }.getOrNull(nth)?.second
        if (got == null || !got.contains(scope)) {
            fail("\"$text\" #$nth is \"$got\", not $scope:\n" +
                tokens.joinToString("\n") { "${it.first.replace("\n", "\\n")}\t${it.second}" })
        }
    }

    fun testHighlighting() {
        val t = tokens()
        assertScope(t, "text", "entity.name.tag.gox")                // in a composite literal
        assertScope(t, "column", "entity.name.tag.gox")              // after return
        assertScope(t, "style", "entity.other.attribute-name.gox")
        assertScope(t, "Gap", "support.type.property-name.gox")
        assertScope(t, "n", "variable", 1)                            // Go inside {n}
        assertScope(t, "visible", "entity.name.tag.gox")
        assertScope(t, "func", "keyword")                             // Go's own grammar
        assertScope(t, "return", "keyword")
    }

    fun testServer() {
        val settings = GiodeSettings.getInstance().state
        settings.path = "/opt/giode/giode"
        settings.gopls = "off"
        val descriptor = GiodeLspServerDescriptor(project)
        assertEquals(listOf("/opt/giode/giode", "lsp"), descriptor.createCommandLine().getCommandLineList(null))
        assertEquals(mapOf("gopls" to "off", "generateOnSave" to true), descriptor.createInitializationOptions())
        assertTrue(descriptor.isSupportedFile(myFixture.configureByText("view.gox", src).virtualFile))
        assertFalse(descriptor.isSupportedFile(myFixture.configureByText("main.go", "package main").virtualFile))
    }
}
