---
title: "Quick start"
description: "Run your first dblp command."
weight: 30
---

Once `dblp` is on your `PATH`:

```bash
dblp --help       # see the command tree
dblp version      # build info
```

This is a fresh scaffold, so the command tree is just `version` for now. Add
your first real command in `cli/`, build on the `dblp` library package,
and document it here.

A good first command usually fetches one thing and prints it as JSON, so the
output pipes straight into `jq` and the rest of your tools.
