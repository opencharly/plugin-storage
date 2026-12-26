# plugin-storage

The capability type `storage`: disk space that a node is given.

## What it provides

- `type:storage` — an entry of `need:` or `use:` that names how much disk space a deployment gets.

## Use it

A repository that names the type declares this plugin in its `charly.yml`, unless its charly has the type built in:

```yaml
plugin:
  storage: '@github.com/opencharly/plugin-storage:<release>'
```

`<release>` is one of the [tags of this repository](https://github.com/opencharly/plugin-storage/tags). Without the
declaration, `charly box validate` answers that no plugin serves the type.

A node then names it:

```yaml
compiler:
  description: Builds disk images.
  need:
    storage:
      root: {size: 40G}
```

- `root` is the only word: the space for everything the deployment writes outside its volumes. For a virtual machine it is the size of the root disk.
- Under `need:`, the deployment does not start on a host that cannot give it. Under `use:`, it then starts without the limit.
- Deployments share the space of the host. With `root: {size: 40G, exclusive: true}`, one deployment has it alone while it runs.
- Data that outlives the deployment belongs in a volume.

`charly box validate`, run in the repository's root, checks how the entries are written.

Full reference: https://opencharly.ai/reference/plugin/github-com-opencharly-plugin-storage/plugin-storage/

## OpenCharly

**The hive coding tool for you and your agents.**

- Documentation: https://opencharly.ai
- Development happens in the [opencharly/opencharly](https://github.com/opencharly/opencharly) umbrella: its README is the development setup, its `AGENTS.md` is the rulebook.
- Issues: file them in this repository, through the org issue form.
