#!/usr/bin/env node
'use strict';
const { check } = require('./index.js');
const [title, description, keyword] = process.argv.slice(2);
if (title === undefined) {
  console.error('usage: serpmeta "<title>" "<meta description>" [keyword]');
  process.exit(2);
}
const r = check(title, description, keyword);
console.log('title       ' + r.titleChars + ' chars, ' + Math.round(r.titlePx) + 'px' + (r.titleCut ? ' (cut)' : ''));
console.log('  shown     ' + r.titleShown);
console.log('description ' + r.descriptionChars + ' chars, ' + Math.round(r.descriptionPx) + 'px' + (r.descriptionCut ? ' (cut)' : ''));
console.log('  shown     ' + r.descriptionShown);
for (const i of r.issues) console.log(i.field + ' ' + i.code + ': ' + i.message);
process.exit(r.ok ? 0 : 1);
