const assert = require('node:assert/strict');
const fs = require('node:fs');
const vm = require('node:vm');
const handlers = {};
const input = {
  name: 'phone', type: 'text', value: '', selectionStart: 0, selectionEnd: 0,
  setAttribute(k, v) { this[k] = v; },
  addEventListener(k, f) { handlers[k] = f; },
  dispatchEvent() {},
  setSelectionRange(a, b) { this.selectionStart = a; this.selectionEnd = b; }
};
const context = { Event: class {}, document: { querySelectorAll: () => [input] }, digitFields: [{name:'phone', phone:true, max:10}] };
vm.runInNewContext(fs.readFileSync('digits.js', 'utf8'), context);
assert.equal(input.type, 'tel');
assert.equal(input.inputmode, 'numeric');
assert.equal(input.maxlength, '10');
let prevented = false;
handlers.paste({clipboardData: {getData: () => '090-123-4567'}, preventDefault() { prevented = true; }});
assert.equal(prevented, true);
assert.equal(input.value, '0901234567');
input.value = '12a34'; input.selectionStart = 3;
handlers.input();
assert.equal(input.value, '1234');
assert.equal(input.selectionStart, 2);
