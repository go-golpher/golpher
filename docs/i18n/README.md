# Translating the quick start

The [English README](../../README.md) is the reference. Localized READMEs cover the introduction, stability warning, installation, first request and navigation. The full technical guides are in English.

1. Check the [open documentation issues](https://github.com/go-golpher/golpher/issues?q=is%3Aopen+label%3Adocumentation). For a new locale, copy a neighboring file and add its link to every language switcher.
2. Translate the prose, keeping API names, commands, code and response bodies unchanged. Test the links from the translated file's directory.
3. Run `node scripts/check-docs.mjs` from the repository root. When the English introduction or quick start changes, the check reports the current source digest. Review the translation before updating its trailing source comment. A matching digest records review of that revision, not linguistic accuracy.
4. Ask a fluent reader to review terminology. Include the language and changed sections in the pull request.
