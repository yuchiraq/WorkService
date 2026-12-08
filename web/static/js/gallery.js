(() => {
  const dialog = document.getElementById('gallery-editor');
  if (!dialog) return;
  const form = document.getElementById('gallery-edit-form');
  const image = document.getElementById('gallery-editor-image');
  const box = image.parentElement;
  const status = form.querySelector('[role="status"]');
  const submit = form.querySelector('[type="submit"]');
  let turns = 0;
  let busy = false;
  let opener;

  function preview() {
    form.elements.turns.value = turns;
    document.getElementById('gallery-editor-angle').textContent = `${turns * 90}°`;
    if (!image.naturalWidth) return;
    const swapped = Math.abs(turns) % 2 === 1;
    const width = swapped ? image.naturalHeight : image.naturalWidth;
    const height = swapped ? image.naturalWidth : image.naturalHeight;
    const scale = Math.min((box.clientWidth - 16) / width, (box.clientHeight - 16) / height, 1);
    image.style.width = `${image.naturalWidth * scale}px`;
    image.style.height = `${image.naturalHeight * scale}px`;
    image.style.transform = `rotate(${turns * 90}deg)`;
    submit.disabled = busy || (!turns && !form.elements.optimize.checked);
  }
  image.addEventListener('load', preview);
  image.addEventListener('error', () => {
    status.textContent = 'Не удалось загрузить предпросмотр. Закройте окно и обновите страницу.';
    submit.disabled = true;
  });
  new ResizeObserver(preview).observe(box);
  document.querySelectorAll('[data-gallery-edit]').forEach(button => {
    button.addEventListener('click', () => {
      opener = button;
      form.reset();
      turns = 0;
      status.textContent = '';
      form.elements.filename.value = button.dataset.name;
      form.elements.revision.value = button.dataset.revision;
      document.getElementById('gallery-editor-name').textContent = button.dataset.name;
      image.style.transform = '';
      image.src = button.dataset.src;
      dialog.showModal();
      preview();
    });
  });
  form.querySelectorAll('[data-gallery-turn]').forEach(button => {
    button.addEventListener('click', () => {
      turns = (turns + Number(button.dataset.galleryTurn)) % 4;
      preview();
    });
  });
  form.elements.optimize.addEventListener('change', preview);
  form.querySelectorAll('[data-gallery-close]').forEach(button => {
    button.addEventListener('click', () => { if (!busy) dialog.close(); });
  });
  dialog.addEventListener('cancel', event => { if (busy) event.preventDefault(); });
  dialog.addEventListener('close', () => opener?.focus());
  form.addEventListener('submit', async event => {
    event.preventDefault();
    if (busy || submit.disabled) return;
    const body = new FormData(form);
    busy = true;
    form.querySelectorAll('button, input').forEach(element => { element.disabled = true; });
    status.textContent = 'Обработка изображения…';
    form.setAttribute('aria-busy', 'true');
    try {
      const response = await fetch(form.action, {method: 'POST', body, credentials: 'same-origin'});
      if (!response.ok) {
        const result = await response.json().catch(() => ({}));
        throw new Error(result.error || 'Не удалось сохранить изображение');
      }
      if (!response.redirected || !new URL(response.url).pathname.endsWith('/gallery')) {
        throw new Error('Войдите в аккаунт заново и повторите сохранение');
      }
      location.assign(response.url);
    } catch (error) {
      status.textContent = error.message;
      window.WorkServiceUI?.feedback(error.message, true);
      busy = false;
      form.removeAttribute('aria-busy');
      form.querySelectorAll('button, input').forEach(element => { element.disabled = false; });
      preview();
    }
  });
})();
