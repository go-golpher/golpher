import { createHash } from 'node:crypto'
import { existsSync, readFileSync, readdirSync } from 'node:fs'
import { dirname, join, resolve, sep } from 'node:path'

const read = file => readFileSync(file, 'utf8').replaceAll('\r\n', '\n')
const root = resolve('.')
const english = read('README.md')
const section = english.match(/## Why Golpher\?([\s\S]*?)## Use your existing/)
if (!section) throw new Error('Update the quick start boundaries in scripts/check-docs.mjs')
const digest = createHash('sha256').update(section[1]).digest('hex')
const blocks = text => JSON.stringify(text.match(/\x60{3}[\s\S]*?\x60{3}/g))
const errors = []
const locales = readdirSync('docs/i18n').filter(name => /^README\..+\.md$/.test(name))
if (!locales.length) errors.push('No translations found')
for (const name of locales) {
  const translation = read(join('docs/i18n', name))
  if (!english.includes('docs/i18n/' + name)) errors.push(name + ': missing language link')
  if (!translation.includes('<!-- source: ' + digest + ' -->')) errors.push(name + ': review against ' + digest)
  if (blocks(translation) !== blocks(section[1])) errors.push(name + ': quick start code differs')
}

function check(dir) {
  for (const entry of readdirSync(dir, { withFileTypes: true })) {
    const file = join(dir, entry.name)
    if (entry.isDirectory() && !['.git', 'node_modules', 'vendor'].includes(entry.name)) check(file)
    if (!entry.isFile() || !file.endsWith('.md')) continue
    const text = read(file).replace(/\x60{3}[\s\S]*?\x60{3}/g, '')
    for (const [, href] of text.matchAll(/(?:\]\(|(?:src|href|srcset)=")([^"\s)]+)/g)) {
      const path = href.split(/[?#]/)[0]
      if (!path || /^(?:[a-z]+:|\/\/)/i.test(path)) continue
      const target = resolve(dirname(file), decodeURIComponent(path))
      if ((target !== root && !target.startsWith(root + sep)) || !existsSync(target)) {
        errors.push(file + ': missing local target ' + path)
      }
    }
  }
}
check('.')
if (errors.length) {
  console.error(errors.join('\n'))
  process.exitCode = 1
} else {
  console.log('Local Markdown links and ' + locales.length + ' translated quick starts checked.')
}
