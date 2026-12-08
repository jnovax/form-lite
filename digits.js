for (const field of digitFields) {
  for (const input of document.querySelectorAll('input')) {
    if (input.name !== field.name || !['text', 'tel'].includes(input.type)) continue;
    if (field.phone) input.type = 'tel';
    input.setAttribute('inputmode', 'numeric');
    if (field.max !== null) input.setAttribute('maxlength', String(field.max));
    const clean = value => value.replace(/[^0-9]/g, '');
    input.addEventListener('input', () => {
      const cursor = input.selectionStart;
      const before = input.value.slice(0, cursor);
      input.value = clean(input.value).slice(0, field.max ?? undefined);
      const position = Math.min(clean(before).length, input.value.length);
      input.setSelectionRange(position, position);
    });
    input.addEventListener('paste', event => {
      if (!event.clipboardData) return;
      event.preventDefault();
      const start = input.selectionStart, end = input.selectionEnd;
      const left = clean(input.value.slice(0, start));
      const inserted = clean(event.clipboardData.getData('text'));
      const right = clean(input.value.slice(end));
      const available = field.max === null ? inserted.length : Math.max(0, field.max - left.length - right.length);
      const accepted = inserted.slice(0, available);
      input.value = left + accepted + right;
      input.setSelectionRange(left.length + accepted.length, left.length + accepted.length);
      input.dispatchEvent(new Event('input', { bubbles: true }));
    });
  }
}
