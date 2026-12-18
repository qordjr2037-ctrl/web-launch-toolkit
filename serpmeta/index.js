'use strict';

const TITLE_FONT_PX = 20;
const TITLE_MAX_PX = 580;
const TITLE_MIN_CHARS = 30;
const TITLE_MAX_CHARS = 60;
const DESCRIPTION_FONT_PX = 14;
const DESCRIPTION_MAX_PX = 920;
const DESCRIPTION_MIN_CHARS = 70;
const ELLIPSIS = '...';

const ASCII = [278, 278, 355, 556, 556, 889, 667, 191, 333, 333, 389, 584, 278, 333, 278, 278, 556, 556, 556, 556, 556, 556, 556, 556, 556, 556, 278, 278, 584, 584, 584, 556, 1015, 667, 667, 722, 722, 667, 611, 778, 722, 278, 500, 667, 556, 833, 722, 778, 667, 778, 722, 667, 611, 722, 667, 944, 667, 667, 611, 278, 278, 278, 469, 556, 333, 556, 556, 500, 556, 556, 278, 556, 556, 222, 222, 500, 222, 833, 556, 556, 556, 556, 333, 500, 278, 556, 500, 722, 500, 500, 500, 334, 260, 334, 584];
const CJK = /[\p{Script=Hangul}\p{Script=Han}\p{Script=Hiragana}\p{Script=Katakana}]/u;

function charWidth(ch) {
  const c = ch.codePointAt(0);
  if (c >= 32 && c <= 126) return ASCII[c - 32];
  if (CJK.test(ch)) return 1000;
  if (/\s/u.test(ch)) return 278;
  return 556;
}

function width(s, sizePx) {
  let total = 0;
  for (const ch of String(s)) total += charWidth(ch);
  return total * sizePx / 1000;
}

function truncate(s, sizePx, maxPx) {
  s = String(s);
  if (width(s, sizePx) <= maxPx) return { text: s, cut: false };
  const limit = maxPx - width(ELLIPSIS, sizePx);
  let out = '';
  let used = 0;
  for (const ch of s) {
    const w = charWidth(ch) * sizePx / 1000;
    if (used + w > limit) break;
    out += ch;
    used += w;
  }
  const i = out.lastIndexOf(' ');
  if (i > out.length / 2) out = out.slice(0, i);
  return { text: out.replace(/[ ,;:-]+$/, '') + ELLIPSIS, cut: true };
}

function repeatedWord(s, n) {
  const counts = new Map();
  for (const w of String(s).toLowerCase().split(/[^\p{L}\p{N}]+/u)) {
    if ([...w].length < 3) continue;
    const k = (counts.get(w) || 0) + 1;
    counts.set(w, k);
    if (k === n) return w;
  }
  return '';
}

function check(title, description, keyword) {
  title = String(title || '').trim();
  description = String(description || '').trim();
  const t = truncate(title, TITLE_FONT_PX, TITLE_MAX_PX);
  const d = truncate(description, DESCRIPTION_FONT_PX, DESCRIPTION_MAX_PX);
  const r = {
    titleChars: [...title].length,
    titlePx: width(title, TITLE_FONT_PX),
    titleShown: t.text,
    titleCut: t.cut,
    descriptionChars: [...description].length,
    descriptionPx: width(description, DESCRIPTION_FONT_PX),
    descriptionShown: d.text,
    descriptionCut: d.cut,
    issues: []
  };
  const add = (field, code, message) => r.issues.push({ field, code, message });
  if (!title) add('title', 'title-missing', 'title is empty');
  else if (r.titleChars < TITLE_MIN_CHARS) add('title', 'title-short', 'title is under 30 characters and wastes the space Google gives it');
  if (r.titleCut) add('title', 'title-cut', 'title is wider than about 580px and will be cut with ...');
  else if (r.titleChars > TITLE_MAX_CHARS) add('title', 'title-long', 'title is over 60 characters and is often cut or rewritten');
  if (!description) add('description', 'description-missing', 'meta description is empty; Google will write its own snippet');
  else if (r.descriptionChars < DESCRIPTION_MIN_CHARS) add('description', 'description-short', 'meta description is under 70 characters');
  if (r.descriptionCut) add('description', 'description-cut', 'meta description is wider than about 920px and will be cut');
  const kw = String(keyword || '').trim().toLowerCase();
  if (kw) {
    const lt = title.toLowerCase();
    const i = lt.indexOf(kw);
    if (i < 0) add('title', 'keyword-not-in-title', 'keyword does not appear in the title');
    else if (i > lt.length / 2) add('title', 'keyword-late-in-title', 'keyword appears in the second half of the title');
    if (!description.toLowerCase().includes(kw)) add('description', 'keyword-not-in-description', 'keyword does not appear in the meta description');
  }
  for (const [field, text] of [['title', title], ['description', description]]) {
    const w = repeatedWord(text, 3);
    if (w) add(field, 'repeated-word', 'the word "' + w + '" is repeated 3 or more times');
  }
  r.ok = r.issues.length === 0;
  return r;
}

module.exports = { check, width, truncate, TITLE_FONT_PX, TITLE_MAX_PX, DESCRIPTION_FONT_PX, DESCRIPTION_MAX_PX };
