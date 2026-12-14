---
title: "Plugins"
weight: 30
---

Plugins are supported in the `~/.local/share/sparkles/plugins` directory.
A plugin needs to be prefixed with `sparkles-` to be discovered by Sparkles.

An example plugin is [available here](https://github.com/ZEISS/builder/blob/main/plugins/sparkles-noop/main.go).

Using [cobra](https://github.com/spf13/cobra) is recommended for plugin development.

> [!NOTE]
> 
> Plugins should be compiled for all supported platforms (Linux, macOS, Windows).
> There will be a plugin manager in the future to also install plugins from the web.
