// Pruebas de core/format.js. Se ejecutan con `node --test "internal/dashboard/jstest/*.test.mjs"`
// desde la raíz del repositorio (véase AGENTS.md); viven fuera de assets/ para no
// embeberse en el binario.
import { test } from 'node:test';
import assert from 'node:assert/strict';

import { parseDate, formatDay, formatDateTime, formatNumber, plural, shortHash } from '../assets/js/core/format.js';

test('parseDate descarta vacíos, fechas inválidas y la fecha cero de Go', () => {
  assert.equal(parseDate(''), null);
  assert.equal(parseDate(null), null);
  assert.equal(parseDate('no es una fecha'), null);
  assert.equal(parseDate('0001-01-01T00:00:00Z'), null);
  assert.equal(parseDate('1999-12-31T12:00:00Z'), null);
  const d = parseDate('2026-10-09T12:00:00Z');
  assert.ok(d instanceof Date);
  assert.equal(d.getUTCFullYear(), 2026);
});

test('formatDay y formatDateTime pintan la fecha en castellano y callan ante la fecha cero', () => {
  assert.equal(formatDay('2026-10-09T12:00:00'), '9 oct 2026');
  assert.match(formatDateTime('2026-10-09T07:58:00'), /^9 oct 2026, 0?7:58$/);
  assert.equal(formatDay('0001-01-01T00:00:00Z'), '');
  assert.equal(formatDateTime(''), '');
});

test('formatNumber agrupa los miles a la española y trata lo no numérico como cero', () => {
  assert.equal(formatNumber(12345), '12.345');
  assert.equal(formatNumber(1234567), '1.234.567');
  assert.equal(formatNumber('abc'), '0');
  assert.equal(formatNumber(undefined), '0');
});

test('plural elige singular solo para uno', () => {
  assert.equal(plural(1, 'skill', 'skills'), '1 skill');
  assert.equal(plural(0, 'skill', 'skills'), '0 skills');
  assert.equal(plural(12345, 'fichero', 'ficheros'), '12.345 ficheros');
});

test('shortHash recorta solo lo que supera la longitud', () => {
  assert.equal(shortHash('abcdef0123456789'), 'abcdef012345…');
  assert.equal(shortHash('abcdef', 12), 'abcdef');
  assert.equal(shortHash('abcdef012345'), 'abcdef012345');
  assert.equal(shortHash('abcdef', 3), 'abc…');
  assert.equal(shortHash(null), '');
});
