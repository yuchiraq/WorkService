package api

import (
	"fmt"
	"html/template"
	"slices"
	"strings"
	"unicode/utf8"

	"project/internal/storage"

	"github.com/gin-gonic/gin"
)

type navItem struct {
	PageID string
	Path   string
	Label  string
}

const topNavActionsContextKey = "topNavActions"

// navigationIcon keeps navigation symbols local and consistent across screen sizes.
func navigationIcon(page string) string {
	icons := map[string]string{
		"dashboard":    `<rect x="3" y="3" width="7" height="7" rx="2"/><rect x="14" y="3" width="7" height="7" rx="2"/><rect x="3" y="14" width="7" height="7" rx="2"/><rect x="14" y="14" width="7" height="7" rx="2"/>`,
		"workers":      `<circle cx="9" cy="8" r="3"/><path d="M3 21v-3a6 6 0 0 1 12 0v3M16 5a3 3 0 0 1 0 6M18 15a5 5 0 0 1 3 5"/>`,
		"objects":      `<path d="M3 21h18M5 21V8l7-5 7 5v13M9 21v-6h6v6M9 10h.01M15 10h.01"/>`,
		"schedule":     `<rect x="3" y="5" width="18" height="16" rx="2"/><path d="M16 3v4M8 3v4M3 11h18M8 15h2M14 15h2M8 18h2"/>`,
		"timesheets":   `<rect x="4" y="3" width="16" height="18" rx="2"/><path d="M8 8h8M8 12h3M8 16h3m3-1 2 2 3-4"/>`,
		"vehicles":     `<path d="m5 7 2-3h10l2 3 2 5v6H3v-6l2-5ZM3 11h18M7 15h.01M17 15h.01M5 18v3M19 18v3"/>`,
		"improvements": `<path d="M9 18h6M10 21h4M8 14a6 6 0 1 1 8 0c-1 1-1 2-1 4H9c0-2 0-3-1-4Z"/>`,
		"users":        `<circle cx="9" cy="8" r="3"/><path d="M3 21v-2a6 6 0 0 1 9-5m6-3 4 2v4c0 2-2 4-4 5-2-1-4-3-4-5v-4l4-2Z"/>`,
		"gallery":      `<rect x="3" y="3" width="18" height="18" rx="2"/><circle cx="8" cy="8" r="1.5"/><path d="m3 17 5-5 4 4 4-6 5 7"/>`,
		"cloud":        `<path d="M6 19a5 5 0 0 1-1-10 7 7 0 0 1 13-2 6 6 0 0 1 0 12H6Z"/>`,
		"settings":     `<path d="M4 7h2m6 0h8M4 17h8m6 0h2"/><circle cx="9" cy="7" r="3"/><circle cx="15" cy="17" r="3"/>`,
		"logout":       `<path d="M9 3H4v18h5M10 12h11m-4-4 4 4-4 4"/>`,
	}
	return `<svg class="nav-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true" focusable="false">` + icons[page] + `</svg>`
}

func profileInitials(name string) string {
	var initials []rune
	for _, part := range strings.Fields(name) {
		r, _ := utf8.DecodeRuneInString(part)
		initials = append(initials, r)
		if len(initials) == 2 {
			break
		}
	}
	return strings.ToUpper(string(initials))
}

func navItemsForStatus(userStatus string) []navItem {
	items := []navItem{
		{PageID: "schedule", Path: "/schedule", Label: "Расписание"},
		{PageID: "timesheets", Path: "/timesheets", Label: "Табель"},
		{PageID: "vehicles", Path: "/vehicles", Label: "Авто"},
		{PageID: "improvements", Path: "/improvements", Label: "Улучшения/ошибки"},
	}
	if userStatus == "admin" {
		items = append([]navItem{
			{PageID: "dashboard", Path: "/dashboard", Label: "Панель"},
			{PageID: "workers", Path: "/workers", Label: "Работники"},
			{PageID: "objects", Path: "/objects", Label: "Объекты"},
		}, items...)
		items = append(items,
			navItem{PageID: "users", Path: "/users", Label: "Пользователи"},
			navItem{PageID: "gallery", Path: "/gallery", Label: "Галерея"},
			navItem{PageID: "cloud", Path: "/cloud", Label: "Моё облако"},
			navItem{PageID: "settings", Path: "/settings", Label: "Настройки"},
		)
	} else {
		items = slices.Insert(items, 1, navItem{PageID: "objects", Path: "/objects", Label: "Объекты"})
	}
	return items
}

func SetTopNavActions(c *gin.Context, html string) {
	if c == nil {
		return
	}
	c.Set(topNavActionsContextKey, strings.TrimSpace(html))
}

func RenderPageToast(c *gin.Context) string {
	message := strings.TrimSpace(c.Query("error"))
	title := "Не удалось выполнить действие"
	className := "is-error"
	role := "alert"
	if message == "" {
		message = strings.TrimSpace(c.Query("success"))
		title = "Готово"
		className = "is-success"
		role = "status"
	}
	if message == "" {
		return ""
	}

	return fmt.Sprintf(`<div class="site-toast %s" role="%s" aria-atomic="true" data-page-toast><div><strong>%s</strong><p>%s</p></div><button type="button" aria-label="Закрыть уведомление" onclick="this.parentElement.remove()">&times;</button></div>`,
		className, role, title, template.HTMLEscapeString(message))
}

// RenderSidebar keeps historical name, but renders topbar with off-canvas navigation.
func RenderSidebar(c *gin.Context, activePage string) string {
	userName := "Пользователь"
	if userNameValue, ok := c.Get("userName"); ok {
		if value, castOK := userNameValue.(string); castOK && strings.TrimSpace(value) != "" {
			userName = value
		}
	}

	userStatus := "user"
	if userStatusValue, ok := c.Get("userStatus"); ok {
		if value, castOK := userStatusValue.(string); castOK && strings.TrimSpace(value) != "" {
			userStatus = value
		}
	}

	navItems := navItemsForStatus(userStatus)
	hiddenItems := map[string]struct{}{}
	if user, err := storage.GetUserByID(c.GetString("userID")); err == nil {
		for _, pageID := range user.HiddenMenuItems {
			hiddenItems[pageID] = struct{}{}
		}
	}

	var nav strings.Builder
	pageTitle := "Раздел"
	for _, item := range navItems {
		if item.PageID == activePage {
			pageTitle = item.Label
		}
		if _, hidden := hiddenItems[item.PageID]; hidden {
			continue
		}
		class := "nav-link"
		current := ""
		if item.PageID == activePage {
			class += " active"
			current = ` aria-current="page"`
		}
		nav.WriteString(fmt.Sprintf(`<a class="%s" href="%s"%s aria-label="%s" title="%s">%s<span class="nav-label">%s</span></a>`, class, item.Path, current, item.Label, item.Label, navigationIcon(item.PageID), item.Label))
	}
	if activePage == "my-profile" {
		pageTitle = "Мой профиль"
	}
	if activePage == "menu-settings" {
		pageTitle = "Настройка меню"
	}

	roleLabel := "Пользователь"
	if userStatus == "admin" {
		roleLabel = "Администратор"
	}

	userInitial := ""
	if utf8.RuneCountInString(userName) > 0 {
		firstRune, _ := utf8.DecodeRuneInString(userName)
		userInitial = strings.ToUpper(string(firstRune))
	}

	csrfToken, _ := c.Get("csrfToken")
	csrfScript := ""
	if token, ok := csrfToken.(string); ok && token != "" {
		csrfScript = fmt.Sprintf(`<script>document.addEventListener('DOMContentLoaded',function(){const t=%q;document.querySelectorAll('form[method="POST"], form[method="post"]').forEach(function(f){if(f.querySelector('input[name="_csrf_token"]')) return; var i=document.createElement('input'); i.type='hidden'; i.name='_csrf_token'; i.value=t; f.appendChild(i);});});</script>`, token)
	}

	topNavActions := ""
	if actionsValue, ok := c.Get(topNavActionsContextKey); ok {
		if value, castOK := actionsValue.(string); castOK {
			topNavActions = strings.TrimSpace(value)
		}
	}
	navInnerClass := "container nav-inner"
	if topNavActions != "" {
		navInnerClass += " has-actions"
	}
	vehicles, _ := storage.GetVehicles()
	floatingAction := renderFloatingActions(c.GetString("userID"), activePage, vehicles)

	uiScript := `<script>(function(){
const body=document.body;
const modal=document.getElementById('app-action-modal');
const modalBody=modal ? modal.querySelector('.action-modal-body') : null;
const modalContent=document.getElementById('app-action-modal-content');
const closeBtn=document.querySelector('[data-modal-close]');
const modalTitle=document.getElementById('app-action-modal-title');
const burger=document.querySelector('[data-mobile-nav-toggle]');
const navOverlay=document.querySelector('[data-nav-overlay]');
const parser=new DOMParser();
const defaultModalTitle='Форма';
let modalRequestSeq=0;
let modalCleanupFns=[];
let lastModalTrigger=null;
let tooltipPortal=null;
let activeHoursCell=null;
let tooltipHideTimer=0;

function syncNavState(){
  if(!burger) return;
  burger.setAttribute('aria-expanded', body.classList.contains('nav-open') ? 'true' : 'false');
}

function normalizePathname(pathname){
  const normalized=(pathname || '/').replace(/\/$/, '');
  return normalized || '/';
}

function normalizeLocation(target){
  try{
    const u=new URL(target, window.location.origin);
    return normalizePathname(u.pathname) + u.search + u.hash;
  }catch(_){
    return target || '';
  }
}

function sameLocation(current, target){
  return normalizeLocation(current) === normalizeLocation(target);
}

function stripModalParams(target){
  try{
    const u=new URL(target, window.location.origin);
    u.searchParams.delete('modal');
    return normalizePathname(u.pathname) + u.search + u.hash;
  }catch(_){
    return target;
  }
}

function getDefaultReturnPath(){
  return window.location.pathname + window.location.search;
}

function getModalReturnPath(){
  return modal ? (modal.getAttribute('data-return-path') || getDefaultReturnPath()) : getDefaultReturnPath();
}

function buildModalURL(url, ret){
  try{
    const u=new URL(url, window.location.origin);
    if(!u.searchParams.has('modal')) u.searchParams.set('modal', '1');
    if(ret && !u.searchParams.has('return')) u.searchParams.set('return', ret);
    u.searchParams.set('_modal_ts', String(Date.now()));
    return u.pathname + u.search + u.hash;
  }catch(_){
    return url;
  }
}

function clearModalCleanup(){
  while(modalCleanupFns.length){
    const fn=modalCleanupFns.pop();
    try{ fn(); }catch(_){}
  }
}

function scheduleHideHoursTooltip(){
  if(!tooltipPortal) return;
  window.clearTimeout(tooltipHideTimer);
  tooltipHideTimer=window.setTimeout(hideHoursTooltip, 120);
}

function cancelHideHoursTooltip(){
  window.clearTimeout(tooltipHideTimer);
}

function ensureTooltipPortal(){
  if(tooltipPortal || !document.body) return;
  tooltipPortal=document.createElement('div');
  tooltipPortal.id='app-hours-tooltip-portal';
  tooltipPortal.className='hours-tooltip-portal';
  tooltipPortal.setAttribute('aria-hidden', 'true');
  tooltipPortal.addEventListener('mouseenter', cancelHideHoursTooltip);
  tooltipPortal.addEventListener('mouseleave', scheduleHideHoursTooltip);
  document.body.appendChild(tooltipPortal);
  body.classList.add('hours-tooltip-portal-ready');
}

function positionHoursTooltip(cell){
  if(!tooltipPortal || !cell || !tooltipPortal.classList.contains('visible')) return;
  const cellRect=cell.getBoundingClientRect();
  const tooltipRect=tooltipPortal.getBoundingClientRect();
  let left=cellRect.left + (cellRect.width / 2) - (tooltipRect.width / 2);
  left=Math.max(12, Math.min(left, window.innerWidth - tooltipRect.width - 12));
  let top=cellRect.top - tooltipRect.height - 12;
  if(top < 96){
    top=cellRect.bottom + 12;
  }
  if(top + tooltipRect.height > window.innerHeight - 12){
    top=Math.max(12, window.innerHeight - tooltipRect.height - 12);
  }
  tooltipPortal.style.left=Math.round(left) + 'px';
  tooltipPortal.style.top=Math.round(top) + 'px';
}

function showHoursTooltip(cell){
  const source=cell ? cell.querySelector('.hours-tooltip') : null;
  if(!source || !source.innerHTML.trim()) return;
  ensureTooltipPortal();
  if(!tooltipPortal) return;
  cancelHideHoursTooltip();
  activeHoursCell=cell;
  tooltipPortal.innerHTML=source.innerHTML;
  tooltipPortal.classList.add('visible');
  tooltipPortal.setAttribute('aria-hidden', 'false');
  positionHoursTooltip(cell);
}

function hideHoursTooltip(){
  cancelHideHoursTooltip();
  activeHoursCell=null;
  if(!tooltipPortal) return;
  tooltipPortal.classList.remove('visible');
  tooltipPortal.setAttribute('aria-hidden', 'true');
  tooltipPortal.innerHTML='';
  tooltipPortal.style.removeProperty('left');
  tooltipPortal.style.removeProperty('top');
}

function bindHoursTooltipListeners(root){
  (root || document).querySelectorAll('.hours-cell').forEach(function(cell){
    if(!cell.querySelector('.hours-tooltip') || cell.hasAttribute('data-hours-tooltip-bound')) return;
    cell.setAttribute('data-hours-tooltip-bound', 'true');
    cell.tabIndex=0;
    cell.setAttribute('aria-label','Подробности: '+cell.querySelector('span').textContent.trim());
    cell.addEventListener('mouseenter', function(){ showHoursTooltip(cell); });
    cell.addEventListener('mouseleave', function(){
      if(!tooltipPortal || !tooltipPortal.matches(':hover')) scheduleHideHoursTooltip();
    });
    cell.addEventListener('focusin', function(){ showHoursTooltip(cell); });
    cell.addEventListener('focusout', scheduleHideHoursTooltip);
    cell.addEventListener('touchstart', function(){ showHoursTooltip(cell); }, { passive: true });
  });
}

function closeTimesheetMenus(){
  document.querySelectorAll('.timesheet-quick-menu.open').forEach(function(menu){
    menu.classList.remove('open', 'open-up');
    const btn=menu.parentElement ? menu.parentElement.querySelector('[data-timesheet-menu-toggle]') : null;
    if(btn) btn.setAttribute('aria-expanded', 'false');
  });
}

function closeNav(){
  const wasOpen=body.classList.contains('nav-open');
  body.classList.remove('nav-open');
  syncNavState();
  if(window.WorkServiceUI) window.WorkServiceUI.syncLayers();
  if(wasOpen && burger && window.innerWidth < 768) burger.focus({preventScroll:true});
}

function ensureBrandAssets(){
  const head=document.head || document.getElementsByTagName('head')[0];
  if(!head) return;
  if(!head.querySelector('link[rel="icon"]')){
    const ico=document.createElement('link');
    ico.rel='icon';
    ico.type='image/x-icon';
    ico.href='/static/img/favicon.ico';
    head.appendChild(ico);
  }
  if(!head.querySelector('link[rel="apple-touch-icon"]')){
    const png=document.createElement('link');
    png.rel='apple-touch-icon';
    png.href='/static/img/logo-192.png';
    head.appendChild(png);
  }
  if(!head.querySelector('link[rel="manifest"]')){
    const manifest=document.createElement('link');
    manifest.rel='manifest';
    manifest.href='/manifest.webmanifest';
    head.appendChild(manifest);
  }
  if(!head.querySelector('meta[name="theme-color"]')){
    const theme=document.createElement('meta');
    theme.name='theme-color';
    theme.content='#f5f1ea';
    head.appendChild(theme);
  }
  if(!head.querySelector('meta[name="apple-mobile-web-app-capable"]')){
    const capable=document.createElement('meta');
    capable.name='apple-mobile-web-app-capable';
    capable.content='yes';
    head.appendChild(capable);
  }
}

function syncThemeMeta(){
  const meta=document.querySelector('meta[name="theme-color"]');
  if(!meta) return;
  const themeColor=getComputedStyle(document.documentElement).getPropertyValue('--theme-color').trim();
  if(themeColor) meta.setAttribute('content', themeColor);
}

function initThemeMeta(){
  syncThemeMeta();
  if(!window.matchMedia) return;
  const media=window.matchMedia('(prefers-color-scheme: dark)');
  const handleChange=function(){
    window.requestAnimationFrame(syncThemeMeta);
  };
  if(media.addEventListener) media.addEventListener('change', handleChange);
  else if(media.addListener) media.addListener(handleChange);
}

function showModalLoading(title){
  if(modalTitle) modalTitle.textContent=title || defaultModalTitle;
  if(!modalContent) return;
  if(modalBody) modalBody.querySelectorAll('[data-page-toast]').forEach(function(toast){ toast.remove(); });
  modalContent.innerHTML='<div class="action-modal-loading" role="status"><div class="action-modal-loading-bar"></div><p>Загрузка...</p></div>';
  if(modalBody) modalBody.scrollTop=0;
}

function executeModalScripts(scope){
  Array.from(scope.querySelectorAll('script')).forEach(function(oldScript){
    const replacement=document.createElement('script');
    Array.from(oldScript.attributes).forEach(function(attr){
      replacement.setAttribute(attr.name, attr.value);
    });
    replacement.text=oldScript.textContent || '';
    const originalAdd=EventTarget.prototype.addEventListener;
    EventTarget.prototype.addEventListener=function(type, listener, options){
      modalCleanupFns.push(function(){
        try{ this.removeEventListener(type, listener, options); }catch(_){}
      }.bind(this));
      return originalAdd.call(this, type, listener, options);
    };
    try{
      oldScript.replaceWith(replacement);
    } finally {
      EventTarget.prototype.addEventListener=originalAdd;
    }
  });
}

function focusFirstModalField(){
  if(!modalContent) return;
  if(window.matchMedia('(pointer: coarse)').matches){
    if(closeBtn) closeBtn.focus({preventScroll:true});
    return;
  }
  const field=modalContent.querySelector('input:not([type="hidden"]):not([disabled]), select:not([disabled]), textarea:not([disabled]), button:not([disabled])');
  if(field && typeof field.focus === 'function'){
    window.requestAnimationFrame(function(){
      try{ field.focus({ preventScroll: true }); }catch(_){ field.focus(); }
    });
  }
}

function renderModalHTML(html, fallbackTitle, returnPath){
  if(!modalContent) return;
  clearModalCleanup();
  const doc=parser.parseFromString(html, 'text/html');
  const pageTitle=(doc.querySelector('title') && doc.querySelector('title').textContent.trim()) || (doc.querySelector('h1') && doc.querySelector('h1').textContent.trim()) || fallbackTitle || defaultModalTitle;
  if(modalTitle) modalTitle.textContent=pageTitle;
  modalContent.innerHTML=doc.body ? doc.body.innerHTML : html;
  if(modal) modal.setAttribute('data-return-path', returnPath || getDefaultReturnPath());
  if(modalBody) modalBody.scrollTop=0;
  bindHoursTooltipListeners(modalContent);
  executeModalScripts(modalContent);
  if(window.WorkServiceUI) window.WorkServiceUI.prepare(modalContent);
  focusFirstModalField();
}

function navigateAfterModal(target){
  const cleanTarget=stripModalParams(target || getModalReturnPath());
  closeModal();
  if(sameLocation(window.location.href, cleanTarget)){
    window.location.reload();
    return;
  }
  window.location.assign(cleanTarget);
}

function closeModal(){
  modalRequestSeq += 1;
  hideHoursTooltip();
  clearModalCleanup();
  if(!modal) return;
  modal.classList.remove('visible');
  modal.setAttribute('aria-hidden', 'true');
  modal.removeAttribute('data-return-path');
  body.classList.remove('modal-open');
  if(window.WorkServiceUI) window.WorkServiceUI.syncLayers();
  if(modalContent) modalContent.innerHTML='';
  if(modalBody) modalBody.querySelectorAll('[data-page-toast]').forEach(function(toast){ toast.remove(); });
  if(lastModalTrigger && document.contains(lastModalTrigger)){
    try{ lastModalTrigger.focus({ preventScroll: true }); }catch(_){ lastModalTrigger.focus(); }
  }
  lastModalTrigger=null;
}

function openModal(url, title, ret, trigger){
  if(!modal || !modalContent || !window.fetch){
    window.location.href=url;
    return;
  }
  const effectiveRet=ret || getDefaultReturnPath();
  const requestURL=buildModalURL(url, effectiveRet);
  const seq=++modalRequestSeq;
  lastModalTrigger=trigger || document.activeElement;
  if(trigger && trigger.getAttribute('data-modal-focus')) lastModalTrigger=document.querySelector(trigger.getAttribute('data-modal-focus')) || lastModalTrigger;
  closeNav();
  closeTimesheetMenus();
  hideHoursTooltip();
  clearModalCleanup();
  modal.classList.add('visible');
  modal.setAttribute('aria-hidden', 'false');
  modal.setAttribute('data-return-path', effectiveRet);
  body.classList.add('modal-open');
  if(window.WorkServiceUI) window.WorkServiceUI.syncLayers();
  showModalLoading(title);
  if(closeBtn) closeBtn.focus({preventScroll:true});
  fetch(requestURL, {
    cache: 'no-store',
    credentials: 'same-origin',
    headers: { 'X-Requested-With': 'XMLHttpRequest' }
  }).then(function(response){
    return response.text().then(function(text){
      return { response: response, text: text };
    });
  }).then(function(payload){
    if(seq !== modalRequestSeq) return;
    if(payload.response.redirected){
      navigateAfterModal(payload.response.url);
      return;
    }
    if(window.WorkServiceUI){
      const error=window.WorkServiceUI.responseError(payload.response,payload.text);
      if(error){ modalContent.innerHTML=''; window.WorkServiceUI.feedback(error); return; }
    }
    renderModalHTML(payload.text, title, effectiveRet);
  }).catch(function(){
    if(seq !== modalRequestSeq) return;
    modalContent.innerHTML='';
    if(window.WorkServiceUI) window.WorkServiceUI.feedback('Не удалось загрузить форму. Проверьте соединение и откройте её снова.');
  });
}

function submitModalForm(form, submitter){
  if(form.getAttribute('aria-busy') === 'true') return;
  const method=(form.getAttribute('method') || 'GET').toUpperCase();
  const action=form.getAttribute('action') || window.location.href;
  const returnPath=getModalReturnPath();
  if(method === 'GET'){
    const data=new URLSearchParams(new FormData(form));
    const target=new URL(action, window.location.origin);
    target.search=data.toString();
    openModal(target.pathname + target.search + target.hash, modalTitle ? modalTitle.textContent : defaultModalTitle, returnPath, submitter);
    return;
  }

  const formData=new FormData(form);
  if(submitter && submitter.name && !formData.has(submitter.name)){
    formData.append(submitter.name, submitter.value || '');
  }

  const hasBinary=Array.from(formData.values()).some(function(value){
    return typeof File !== 'undefined' && value instanceof File && value.name;
  });
  const headers={ 'X-Requested-With': 'XMLHttpRequest' };
  let requestBody=formData;
  if(!hasBinary){
    const params=new URLSearchParams();
    formData.forEach(function(value, key){
      if(typeof value === 'string') params.append(key, value);
    });
    requestBody=params;
    headers['Content-Type']='application/x-www-form-urlencoded; charset=UTF-8';
  }

  const seq=++modalRequestSeq;
  if(window.WorkServiceUI) window.WorkServiceUI.beginSubmission(form, submitter);

  fetch(action, {
    method: method,
    body: requestBody,
    cache: 'no-store',
    credentials: 'same-origin',
    headers: headers
  }).then(function(response){
    return response.text().then(function(text){
      return { response: response, text: text };
    });
  }).then(function(payload){
    if(seq !== modalRequestSeq) return;
    if(window.WorkServiceUI){
      const error=window.WorkServiceUI.responseError(payload.response,payload.text);
      if(error){ window.WorkServiceUI.feedback(error); return; }
      if(payload.response.redirected) window.WorkServiceUI.rememberSuccess(payload.response.url);
    }
    if(payload.response.redirected){
      navigateAfterModal(payload.response.url);
      return;
    }
    renderModalHTML(payload.text, modalTitle ? modalTitle.textContent : defaultModalTitle, returnPath);
  }).catch(function(){
    if(seq !== modalRequestSeq) return;
    if(window.WorkServiceUI) window.WorkServiceUI.feedback('Нет ответа от сервера. Данные остались в форме. Проверьте, сохранилась ли запись, прежде чем отправлять её повторно.');
  }).finally(function(){
    if(window.WorkServiceUI) window.WorkServiceUI.endSubmission(form);
  });
}

ensureBrandAssets();
initThemeMeta();
ensureTooltipPortal();

if ('serviceWorker' in navigator) {
  window.addEventListener('load', function(){ navigator.serviceWorker.register('/sw.js').catch(function(){}); });
}

function siteNotificationsSupported(){
  return 'Notification' in window;
}
function siteNotificationsStored(){
  try { return localStorage.getItem('siteNotificationsEnabled') === '1'; } catch(e) { return false; }
}
function storeSiteNotificationsEnabled(){
  try { localStorage.setItem('siteNotificationsEnabled', '1'); } catch(e) {}
}
function siteNotificationsEnabled(){
  return siteNotificationsSupported() && Notification.permission === 'granted' && siteNotificationsStored();
}
function showSiteNotification(title, options){
  if(!siteNotificationsEnabled()) return;
  const payload=Object.assign({ icon: '/static/img/logo-192.png', badge: '/static/img/logo-192.png' }, options || {});
  if(navigator.serviceWorker && navigator.serviceWorker.ready){
    navigator.serviceWorker.ready.then(function(reg){ reg.showNotification(title, payload); }).catch(function(){
      try { new Notification(title, payload); } catch(e) {}
    });
    return;
  }
  try { new Notification(title, payload); } catch(e) {}
}
function updateSiteNotificationControls(){
  document.querySelectorAll('[data-site-notification-status]').forEach(function(el){
    if(!siteNotificationsSupported()){
      el.textContent='Браузер не поддерживает уведомления';
      return;
    }
    if(Notification.permission === 'granted'){
      el.textContent=siteNotificationsEnabled() ? 'Уведомления сайта включены' : 'Разрешение есть, уведомления сайта выключены';
    } else if(Notification.permission === 'denied'){
      el.textContent='Уведомления запрещены в настройках браузера';
    } else {
      el.textContent='Уведомления не включены';
    }
  });
  document.querySelectorAll('[data-enable-site-notifications]').forEach(function(btn){
    if(!siteNotificationsSupported()){
      btn.disabled=true;
      return;
    }
    btn.textContent=siteNotificationsEnabled() ? 'Включены' : 'Включить';
    btn.disabled=Notification.permission === 'denied';
  });
}
window.appSiteNotify=showSiteNotification;
updateSiteNotificationControls();
document.addEventListener('DOMContentLoaded',updateSiteNotificationControls);

document.addEventListener('click', function(e){
  const notificationBtn=e.target.closest('[data-enable-site-notifications]');
  if(notificationBtn){
    e.preventDefault();
    if(!siteNotificationsSupported()) return;
    Notification.requestPermission().then(function(permission){
      if(permission === 'granted'){
        storeSiteNotificationsEnabled();
        showSiteNotification('Уведомления включены', { body: 'Сайт сможет показывать уведомления на этом устройстве, пока приложение активно.' });
      }
      updateSiteNotificationControls();
    });
    return;
  }

  const trigger=e.target.closest('[data-modal-url]');
  if(trigger){
    e.preventDefault();
    openModal(trigger.getAttribute('data-modal-url'), trigger.getAttribute('data-modal-title'), trigger.getAttribute('data-modal-return'), trigger);
    return;
  }

  const btn=e.target.closest('[data-timesheet-menu-toggle]');
  if(btn){
    e.preventDefault();
    const menu=btn.nextElementSibling;
    if(!menu || !menu.classList.contains('timesheet-quick-menu')) return;
    const isOpen=menu.classList.contains('open');
    closeTimesheetMenus();
    if(isOpen) return;
    menu.classList.add('open');
    menu.classList.remove('open-up');
    btn.setAttribute('aria-expanded', 'true');
    menu.style.position='fixed';
    menu.style.transform='none';
    menu.style.bottom='auto';
    const rect=menu.getBoundingClientRect();
    const needDown=rect.height + 12;
    const triggerRect=btn.getBoundingClientRect();
    const freeDown=window.innerHeight - triggerRect.bottom;
    const freeUp=triggerRect.top;
    const top=freeDown < needDown && freeUp > freeDown ? triggerRect.top-rect.height-6 : triggerRect.bottom+6;
    menu.style.left=Math.max(8,Math.min(triggerRect.left,window.innerWidth-rect.width-8))+'px';
    menu.style.top=Math.max(8,Math.min(top,window.innerHeight-rect.height-8))+'px';
    return;
  }

  if(!e.target.closest('.timesheet-quick-menu')) closeTimesheetMenus();
  if(!e.target.closest('.hours-cell') && !e.target.closest('#app-hours-tooltip-portal')) hideHoursTooltip();
});

if(modalContent){
  modalContent.addEventListener('submit', function(e){
    if(e.defaultPrevented) return;
    const form=e.target.closest('form');
    if(!form) return;
    if(form.target && form.target !== '_self') return;
    e.preventDefault();
    submitModalForm(form, e.submitter || document.activeElement);
  });

  modalContent.addEventListener('click', function(e){
    const link=e.target.closest('a[href]');
    if(!link || link.hasAttribute('data-modal-url')) return;
    if(link.hasAttribute('download')) return;
    if(link.target && link.target !== '_self') return;
    const rawHref=link.getAttribute('href');
    if(!rawHref || rawHref.charAt(0) === '#' || /^javascript:/i.test(rawHref) || /^mailto:/i.test(rawHref) || /^tel:/i.test(rawHref)) return;
    let target;
    try{
      target=new URL(rawHref, window.location.origin);
    }catch(_){
      return;
    }
    if(target.origin !== window.location.origin) return;
    e.preventDefault();
    navigateAfterModal(target.pathname + target.search + target.hash);
  });
}

if(closeBtn) closeBtn.addEventListener('click', closeModal);
if(modal) modal.addEventListener('click', function(e){
  if(e.target === modal) closeModal();
});
if(burger) burger.addEventListener('click', function(){
  if(body.classList.contains('nav-open')){ closeNav(); return; }
  body.classList.add('nav-open');
  syncNavState();
  if(window.WorkServiceUI) window.WorkServiceUI.syncLayers();
  const current=document.querySelector('.side-nav .nav-link.active') || document.querySelector('.side-nav-user');
  if(current) current.focus({preventScroll:true});
});
const navClose=document.querySelector('[data-nav-close]');
if(navClose) navClose.addEventListener('click',closeNav);
if(navOverlay) navOverlay.addEventListener('click', closeNav);
document.querySelectorAll('.side-nav-links a').forEach(function(a){
  a.addEventListener('click', closeNav);
});
window.addEventListener('load', function(){
  bindHoursTooltipListeners(document);
});
window.setTimeout(function(){
  bindHoursTooltipListeners(document);
}, 0);
window.addEventListener('resize', function(){
  if(window.innerWidth >= 768) closeNav();
  if(activeHoursCell) positionHoursTooltip(activeHoursCell);
});
window.addEventListener('scroll', function(){
  if(activeHoursCell) positionHoursTooltip(activeHoursCell);
}, true);
document.addEventListener('keydown', function(e){
  if(e.key === 'Escape'){
    if(document.querySelector('dialog[open]')) return;
    hideHoursTooltip();
    closeTimesheetMenus();
    closeModal();
    closeNav();
  }
});

syncNavState();
})();</script>`

	return fmt.Sprintf(`
<link rel="stylesheet" href="/static/css/navigation.css?v=2">
<a class="skip-link" href="#main-content">К содержимому</a>
<header class="top-nav">
  <div class="%s">
    <button class="mobile-nav-toggle" type="button" data-mobile-nav-toggle aria-label="Меню" aria-controls="site-navigation" aria-expanded="false">
      <svg viewBox="0 0 24 24" aria-hidden="true">
        <rect x="3.5" y="4.5" width="17" height="15" rx="4"></rect>
        <path d="M8.5 8h8"></path>
        <path d="M8.5 12h8"></path>
        <path d="M8.5 16h5"></path>
        <path d="M6.5 7.5v9"></path>
      </svg>
    </button>
    <div class="top-nav-title-wrap">
      <span class="top-nav-eyebrow">АВАЮССТРОЙ</span>
      <h1 class="top-nav-title">%s</h1>
    </div>
    <div class="top-nav-actions">%s</div>
  </div>
</header>
<div class="side-nav-overlay" data-nav-overlay></div>
<aside class="side-nav" id="site-navigation" aria-label="Навигация">
  <div class="side-nav-brand"><button class="sidebar-toggle" type="button" data-sidebar-toggle aria-controls="site-navigation" aria-expanded="true" aria-label="Свернуть меню" title="Свернуть меню"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><rect x="3" y="4" width="18" height="16" rx="3"/><path d="M9 4v16m7-12-4 4 4 4"/></svg></button><img src="/static/img/logo.svg" alt="АВАЮССТРОЙ"><div class="side-nav-brand-copy"><strong>ЧСУП "АВАЮССТРОЙ"</strong><small>система управления работами</small></div><button class="nav-dismiss" type="button" data-nav-close aria-label="Закрыть меню" title="Закрыть меню">&times;</button></div>
  <a class="side-nav-user" href="/profile" aria-label="Мой профиль" title="Мой профиль"><span class="user-avatar">%s</span><div><strong>%s</strong><small>%s</small></div></a>
  <nav class="side-nav-links">%s</nav>
  <div class="side-nav-footer">
  <a class="btn btn-secondary side-nav-menu-settings" href="/profile/menu" aria-label="Настроить меню" title="Настроить меню">`+navigationIcon("settings")+`<span class="nav-label">Меню</span></a>
  <a class="btn btn-secondary side-nav-logout" href="/logout" aria-label="Выйти" title="Выйти">`+navigationIcon("logout")+`<span class="nav-label">Выйти</span></a>
  </div>
</aside>
%s
<div class="action-modal" id="app-action-modal" tabindex="-1" aria-hidden="true" role="dialog" aria-modal="true" aria-labelledby="app-action-modal-title">
  <div class="action-modal-sheet">
    <div class="action-modal-header"><strong id="app-action-modal-title">Форма</strong><button type="button" class="action-modal-close" data-modal-close aria-label="Закрыть">&times;</button></div>
    <div class="action-modal-body"><div id="app-action-modal-content" class="action-modal-content"></div></div>
  </div>
</div><link rel="stylesheet" href="/static/css/quick-actions.css?v=1">%s%s<script src="/static/js/ui.js?v=20" defer></script><script src="/static/js/motion.js?v=2" defer></script><script src="/static/js/quick-actions.js?v=2" defer></script>`, navInnerClass, pageTitle, topNavActions, template.HTMLEscapeString(userInitial), template.HTMLEscapeString(userName), roleLabel, nav.String(), floatingAction, csrfScript, uiScript)
}

func IsModalRequest(c *gin.Context) bool {
	return c.Query("modal") == "1"
}

func CSRFHiddenInput(c *gin.Context) string {
	csrfToken, _ := c.Get("csrfToken")
	if token, ok := csrfToken.(string); ok && token != "" {
		return `<input type="hidden" name="_csrf_token" value="` + token + `">`
	}
	return ""
}
