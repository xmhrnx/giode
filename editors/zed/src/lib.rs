//! Giode's Zed extension: runs the Giode CLI's language server for .gox
//! files (`giode lsp`).

use zed_extension_api::{self as zed, settings::LspSettings, LanguageServerId, Result};

struct Giode;

impl zed::Extension for Giode {
    fn new() -> Self {
        Giode
    }

    fn language_server_command(
        &mut self,
        _id: &LanguageServerId,
        worktree: &zed::Worktree,
    ) -> Result<zed::Command> {
        let binary = LspSettings::for_worktree("giode", worktree)
            .ok()
            .and_then(|s| s.binary);
        let path = binary
            .as_ref()
            .and_then(|b| b.path.clone())
            .or_else(|| worktree.which("giode"))
            .ok_or_else(|| {
                "giode isn't on PATH: install the Giode CLI (https://giode.dev/docs/cli), \
                 or set lsp.giode.binary.path in Zed's settings"
                    .to_string()
            })?;
        let args = binary
            .and_then(|b| b.arguments)
            .unwrap_or_else(|| vec!["lsp".to_string()]);
        Ok(zed::Command {
            command: path,
            args,
            env: worktree.shell_env(),
        })
    }

    fn language_server_initialization_options(
        &mut self,
        _id: &LanguageServerId,
        worktree: &zed::Worktree,
    ) -> Result<Option<zed::serde_json::Value>> {
        Ok(LspSettings::for_worktree("giode", worktree)
            .ok()
            .and_then(|s| s.initialization_options))
    }
}

zed::register_extension!(Giode);
