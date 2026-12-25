const test = require('node:test'),
  assert = require('node:assert/strict');
const fs = require('node:fs'),
  path = require('node:path'),
  vm = require('node:vm'),
  ts = require('typescript');

const module_ = { exports: {} };
vm.runInNewContext(
  ts.transpileModule(
    fs.readFileSync(path.join(__dirname, '../src/app/pages/team/team-tasks.ts'), 'utf8'),
    { compilerOptions: { module: ts.ModuleKind.CommonJS, target: ts.ScriptTarget.ES2022 } },
  ).outputText,
  { module: module_, exports: module_.exports, Date },
);
const { isOverdue, localDate, tasksByStatus } = module_.exports;

test('a task is overdue only after its deadline and only while unfinished', () => {
  const today = '2026-12-25';
  assert.equal(isOverdue({ status: 'todo', due_date: '2026-12-24' }, today), true);
  assert.equal(isOverdue({ status: 'todo', due_date: '2026-12-25' }, today), false);
  assert.equal(isOverdue({ status: 'done', due_date: '2026-12-24' }, today), false);
  assert.equal(isOverdue({ status: 'todo', due_date: null }, today), false);
});

test('today is taken from the local calendar', () => {
  assert.equal(localDate(new Date(2026, 0, 5, 0, 30)), '2026-01-05');
});

test('columns are ordered by deadline with undated tasks last', () => {
  const tasks = [
    { id: 1, status: 'todo', due_date: null },
    { id: 2, status: 'todo', due_date: '2026-12-30' },
    { id: 3, status: 'done', due_date: '2026-12-01' },
    { id: 4, status: 'todo', due_date: '2026-12-26' },
  ];
  assert.deepEqual(Array.from(tasksByStatus(tasks, 'todo'), (task) => task.id), [4, 2, 1]);
});
