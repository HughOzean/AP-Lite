'use strict';

const $ = (id) => document.getElementById(id);
const api = () => window.go.main.App;
const supported = ['wav', 'mp3', 'flac', 'ogg', 'aud', 'wma', 'm4a', 'aac', 'opus', 'aiff', 'aif', 'm3u', 'm3u8'];
const copy = {
  zh: {
    updates:'软件更新', updateCheck:'检查更新', updateRestart:'立即重启并更新', updateIdle:'自动检查更新已开启', updateChecking:'正在检查更新…', updateDownloading:'正在下载更新…', updateReady:'更新已就绪，将在退出时安装', updateCurrent:'已是最新版本', updateError:'检查或安装更新失败', updateUnsupported:'此版本不支持自动更新', updateApplying:'正在安装更新…',
    settings:'设置', close:'关闭', idle:'待播放', playing:'正在播放', paused:'已暂停', ended:'播放结束', error:'播放出错', loading:'正在打开',
    noTrack:'尚未选择音频', playlist:'播放列表', add:'打开文件', save:'保存播放列表', empty:'播放列表为空', dropHint:'将音频或播放列表拖到这里',
    previous:'上一首', next:'下一首', play:'播放', pause:'暂停', replay:'重新播放', seek:'播放进度', repeatOff:'列表循环关', repeatOn:'列表循环开',
    mute:'静音', unmute:'取消静音', volume:'音量', remove:'从列表移除', language:'界面语言', dark:'深色模式', autoFolder:'自动读取同文件夹音频',
    mini:'切换至迷你播放条', expand:'展开完整播放器', dragBar:'拖动播放条', floatingLyrics:'桌面悬浮歌词（置顶）',
    subtitles:'字幕样式', subtitlePreview:'字幕预览', subtitleBackground:'背景板颜色', subtitleOpacity:'背景板不透明度',
    subtitleForeground:'字幕颜色', subtitleShadow:'文字阴影', subtitleStroke:'文字描边', subtitleOutline:'描边颜色',
    minimize:'最小化', maximize:'最大化或还原窗口', quit:'关闭播放器',
    contextMenu:'添加到 Windows 右键菜单', associations:'默认音频播放器', setDefault:'设置默认播放器',
    macHint:'选择用 AP Lite 打开的文件格式。', winHint:'勾选文件格式后，在 Windows 默认应用中确认关联。',
    applied:'已提交默认播放器设置', saved:'播放列表已保存', skipped:'部分文件无法导入', failure:'操作失败', unavailable:'桌面播放器连接失败'
  },
  en: {
    updates:'Software updates', updateCheck:'Check for updates', updateRestart:'Restart and update', updateIdle:'Automatic updates are on', updateChecking:'Checking for updates…', updateDownloading:'Downloading update…', updateReady:'Update ready. It will install when you quit.', updateCurrent:'You’re up to date', updateError:'Update failed', updateUnsupported:'Automatic updates are unavailable for this build', updateApplying:'Installing update…',
    settings:'Settings', close:'Close', idle:'Ready', playing:'Now playing', paused:'Paused', ended:'Playback finished', error:'Playback error', loading:'Opening',
    noTrack:'No track selected', playlist:'Playlist', add:'Open files', save:'Save playlist', empty:'Your playlist is empty', dropHint:'Drop audio files or a playlist here',
    previous:'Previous track', next:'Next track', play:'Play', pause:'Pause', replay:'Play again', seek:'Seek', repeatOff:'Repeat playlist off', repeatOn:'Repeat playlist on',
    mute:'Mute', unmute:'Unmute', volume:'Volume', remove:'Remove from playlist', language:'Language', dark:'Dark mode', autoFolder:'Load audio from the same folder',
    mini:'Switch to mini player', expand:'Expand player', dragBar:'Drag playback bar', floatingLyrics:'Always-on-top desktop lyrics',
    subtitles:'Subtitle appearance', subtitlePreview:'Subtitle preview', subtitleBackground:'Background color', subtitleOpacity:'Background opacity',
    subtitleForeground:'Text color', subtitleShadow:'Text shadow', subtitleStroke:'Text outline', subtitleOutline:'Outline color',
    minimize:'Minimize', maximize:'Maximize or restore window', quit:'Close player',
    contextMenu:'Add to Windows context menu', associations:'Default audio player', setDefault:'Set default player',
    macHint:'Select the file types to open with AP Lite.', winHint:'Choose file types, then confirm their associations in Windows Default apps.',
    applied:'Default player settings requested', saved:'Playlist saved', skipped:'Some files could not be loaded', failure:'Action failed', unavailable:'Could not connect to the desktop player'
  }
};

const paths = {
  mini:'<rect x="3" y="4" width="18" height="16" rx="2"/><rect x="10" y="12" width="8" height="5" rx="1" fill="currentColor" stroke="none"/>',
  expand:'<rect x="3" y="4" width="18" height="16" rx="2"/><path d="M7 13V8h5m-5 0 6 6"/>',
  minimize:'<path d="M4 12h16"/>', maximize:'<rect x="4.5" y="4.5" width="15" height="15" rx="1.5"/>',
  settings:'<path d="m9.5 3-.6 2.2-1.7 1L5 5.6 3 9l1.6 1.6v2.8L3 15l2 3.4 2.2-.6 1.7 1 .6 2.2h4.9l.6-2.2 1.7-1 2.2.6L21 15l-1.6-1.6v-2.8L21 9l-2-3.4-2.2.6-1.7-1-.6-2.2z"/><circle cx="12" cy="12" r="3"/>',
  play:'<path d="M8 5.5v13l10-6.5z" fill="currentColor" stroke-linejoin="round"/>',
  pause:'<path d="M8.5 6v12m7-12v12" stroke-width="3.5"/>',
  previous:'<path d="M6 6v12m12-12-9 6 9 6z" fill="currentColor"/>',
  next:'<path d="M18 6v12M6 6l9 6-9 6z" fill="currentColor"/>',
  repeat:'<path d="m15 2.8 3.3 3.3-3.3 3.3M6 12V9.8A3.7 3.7 0 0 1 9.7 6H18M9 21.2l-3.3-3.3L9 14.6m9-2.6v2.2a3.7 3.7 0 0 1-3.7 3.8H6"/>',
  volume:'<path d="M11 4.8 6.5 9H3v6h3.5l4.5 4.2zM15 8.2a5.5 5.5 0 0 1 0 7.6m3-10.4a9.5 9.5 0 0 1 0 13.2"/>',
  muted:'<path d="M11 4.8 6.5 9H3v6h3.5l4.5 4.2zM16 9l5 6m0-6-5 6"/>',
  save:'<path d="M5 19h14M12 3v11m-4-4 4 4 4-4"/>',
  x:'<path d="m6 6 12 12m0-12L6 18"/>', plus:'<path d="M12 5v14M5 12h14"/>',
  files:'<path d="M7.5 3h7l4 4v12a1.5 1.5 0 0 1-1.5 1.5H7.5A1.5 1.5 0 0 1 6 19V4.5A1.5 1.5 0 0 1 7.5 3zm6.5.5V8h4.5M10 16.5c0 1.8-2.8 1.9-2.8.3 0-.9 1.3-1.5 2.8-1.2v-4l4-1v4.8c0 1.8-2.8 1.9-2.8.3 0-.9 1.3-1.5 2.8-1.2"/>',
  active:'<path d="M5 9v6m7-11v16m7-13v10" stroke-width="3"/>'
};

const defaultSubtitleStyle = {background:'#29292a', opacity:92, foreground:'#efb585', shadow:false, stroke:false, outline:'#171717'};
let settings = {language:'zh', dark:true, autoFolder:false, floatingLyrics:false, contextMenu:false, formats:[], volume:.8, platform:'', subtitleStyle:{...defaultSubtitleStyle}};
let subtitleDraft = null;
let mini = false, changingMode = false;
let polling = false, pollRequested = false;
let tracks = [], current = null, status = 'stopped', position = 0, lines = [];
let repeat = false, seeking = false, previousVolume = .8, pollTimer, messageTimer, volumeTimer;
let transportTail = Promise.resolve(), transportJobs = 0, revision = 0;
let settingsTail = Promise.resolve(), settingsRevision = 0;
const rowFor = new Map();
const rowHeight = 52;
const tracksByPath = new Map();
let viewportFrame = 0, viewportTimer;

function pathKey(path) { return settings.platform === 'windows' ? path.toLowerCase() : path; }
function hasTrack(track) { return !!track && tracksByPath.get(pathKey(track.path)) === track; }

function tr(key) { return (copy[settings.language] || copy.zh)[key] || key; }
function icon(element, name) {
  if (element.dataset.shownIcon === name) return;
  element.innerHTML = '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.65" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">' + paths[name] + '</svg>';
  element.dataset.shownIcon = name;
}
function label(element, key) { element.title = tr(key); element.setAttribute('aria-label', tr(key)); }
function time(seconds) {
  const total = Math.max(0, Math.floor(Number(seconds) || 0));
  const minutes = Math.floor(total / 60);
  return (minutes >= 60 ? Math.floor(minutes/60) + ':' + String(minutes%60).padStart(2, '0') : minutes) + ':' + String(total%60).padStart(2,'0');
}
function errorText(error) { return error?.message || String(error); }
function notify(text, failed = false) {
  clearTimeout(messageTimer);
  // A modal dialog sits above the page's stacking context.
  const parent = $('settings').open ? $('settings') : document.body;
  parent.append($('message'));
  $('message-text').textContent = text;
  $('message').hidden = false;
  messageTimer = setTimeout(() => { $('message').hidden = true; }, failed ? 9000 : 3200);
}
function report(error) { notify(tr('failure') + ' · ' + errorText(error), true); }
function handle(promise) { Promise.resolve(promise).catch(report); }
function rangeFill(input) { input.style.setProperty('--fill', (100 * input.value / (+input.max || 1)) + '%'); }
function showVolume() {
  $('volume').value = Math.round(settings.volume * 100);
  rangeFill($('volume'));
  icon($('mute'), settings.volume ? 'volume' : 'muted');
  label($('mute'), settings.volume ? 'mute' : 'unmute');
}
function readSettings(value) {
  return {...settings, ...value, formats: Array.isArray(value?.formats) ? value.formats : [],
    subtitleStyle:{...defaultSubtitleStyle, ...value?.subtitleStyle}};
}
function drawSubtitleStyle() {
  const style = {...settings.subtitleStyle, ...subtitleDraft};
  const css = document.documentElement.style;
  const alpha = Math.round(style.opacity * 255 / 100).toString(16).padStart(2, '0');
  css.setProperty('--subtitle-background', style.background + alpha);
  css.setProperty('--subtitle-foreground', style.foreground);
  css.setProperty('--subtitle-stroke', style.stroke ? '1.5px ' + style.outline : '0 transparent');
  css.setProperty('--subtitle-shadow', style.shadow ? '0 2px 3px rgba(0,0,0,.85)' : 'none');
  $('opacity-value').textContent = style.opacity + '%';
  $('subtitle-opacity').setAttribute('aria-valuetext', style.opacity + '%');
  for (const input of $('subtitle-settings').querySelectorAll('[data-subtitle]')) {
    const key = input.dataset.subtitle;
    if (input.type === 'checkbox') input.checked = style[key];
    else if (input.value !== String(style[key])) input.value = style[key];
    if (key === 'outline') input.disabled = !style.stroke;
  }
  rangeFill($('subtitle-opacity'));
}
let updateState = {status:'idle', current:''};
const updateLabels = {idle:'updateIdle', checking:'updateChecking', downloading:'updateDownloading',
  ready:'updateReady', current:'updateCurrent', error:'updateError', unsupported:'updateUnsupported', applying:'updateApplying'};
function drawUpdate() {
  const {status, current, latest, error} = updateState;
  const parts = [current ? 'v' + current : '', tr(updateLabels[status] || 'updateIdle')];
  if (latest && (status === 'ready' || status === 'downloading')) parts.push('v' + latest);
  if (error && (status === 'error' || status === 'unsupported')) parts.push(error);
  $('update-status').textContent = parts.filter(Boolean).join(' · ');
  $('update-action').textContent = tr(status === 'ready' ? 'updateRestart' : 'updateCheck');
  $('update-action').disabled = ['checking','downloading','unsupported','applying'].includes(status);
}
function receiveUpdate(value) {
  if (value && value.status) { updateState = value; drawUpdate(); }
}
function translate() {
  drawUpdate();
  document.documentElement.lang = settings.language === 'en' ? 'en' : 'zh-CN';
  document.documentElement.dataset.theme = settings.dark ? 'dark' : 'light';
  document.documentElement.dataset.platform = settings.platform;
  document.querySelectorAll('[data-text]').forEach(el => { el.textContent = tr(el.dataset.text); });
  document.querySelectorAll('[data-label]').forEach(el => label(el, el.dataset.label));
  $('language').value = settings.language;
  $('dark').checked = settings.dark;
  $('auto-folder').checked = settings.autoFolder;
  $('floating-lyrics').checked = settings.floatingLyrics;
  $('context-menu').checked = settings.contextMenu;
  $('context-option').hidden = settings.platform !== 'windows';
  $('associate-hint').textContent = tr(settings.platform === 'windows' ? 'winHint' : 'macHint');
  $('formats').querySelectorAll('input').forEach(el => { el.checked = settings.formats.includes(el.value); });
  $('set-default').disabled = !settings.formats.length;
  for (const [track, row] of rowFor) labelRemove(row, track);
  showVolume();
  drawSubtitleStyle();
  drawPlayer();
}

function nextLineIndex(seconds) {
  let low = 0, high = lines.length;
  while (low < high) {
    const middle = (low + high) >> 1;
    if (lines[middle].time <= seconds) low = middle + 1;
    else high = middle;
  }
  return low;
}
function drawClock(seconds) {
  const duration = current?.duration || 0;
  $('elapsed').textContent = time(seconds);
  $('duration').textContent = duration ? time(duration) : '0:00';
  $('seek').max = duration || 1;
  $('seek').value = duration ? Math.min(seconds, duration) : 0;
  $('seek').disabled = !current || !duration || status === 'loading';
  rangeFill($('seek'));
  $('lyrics').hidden = !lines.length;
  const next = nextLineIndex(seconds);
  const lyric = next ? lines[next - 1].text : '';
  if ($('lyrics').textContent !== lyric) {
    $('lyrics').textContent = lyric;
    $('lyrics').title = lyric;
    $('lyrics').scrollTop = 0;
  }
}
function drawPlayer() {
  const statusKey = status === 'stopped' ? 'idle' : status;
  document.querySelector('.player').dataset.status = status;
  $('status-label').textContent = tr(statusKey);
  $('track-title').textContent = current?.title || tr('noTrack');
  $('track-title').title = current?.path || '';
  $('track-format').textContent = current?.format || '';
  $('track-artist').textContent = current?.artist || '';
  $('track-detail').hidden = !current;
  icon($('play'), status === 'playing' ? 'pause' : 'play');
  label($('play'), status === 'playing' ? 'pause' : status === 'ended' ? 'replay' : 'play');
  $('play').disabled = !tracks.length || status === 'loading';
  $('previous').disabled = !tracks.length;
  $('next').disabled = !tracks.length || (!repeat && current?.index === tracks.length-1);
  $('repeat').setAttribute('aria-pressed', String(repeat));
  label($('repeat'), repeat ? 'repeatOn' : 'repeatOff');
  if (!seeking) drawClock(position);
}
function labelRemove(row, track) {
  const button = row.querySelector('.track-remove');
  button.title = tr('remove');
  button.setAttribute('aria-label', tr('remove') + ' · ' + track.title);
}
function updateRow(track) {
  const row = rowFor.get(track);
  if (!row) return;
  const active = track === current;
  row.dataset.current = String(active);
  const indexEl = row.querySelector('.track-index');
  if (active) icon(indexEl, status === 'playing' ? 'active' : 'play');
  else { delete indexEl.dataset.shownIcon; indexEl.textContent = String(track.index + 1).padStart(2, '0'); }
  row.querySelector('.track-main').setAttribute('aria-current', String(active));
  row.querySelector('.track-name').textContent = track.title;
  row.querySelector('.track-by').textContent = track.artist || '';
  row.querySelector('.track-time').textContent = track.duration > 0 ? time(track.duration) : '—';
  labelRemove(row, track);
}
function addRow(track) {
  const row = document.createElement('li');
  row.className = 'track';
  row.innerHTML = '<button type="button" class="track-main"><span class="track-index" aria-hidden="true"></span><span class="track-info"><span class="track-name" dir="auto"></span><span class="track-by" dir="auto"></span></span><span class="track-ext"></span><span class="track-time"></span></button><button type="button" class="icon-button track-remove"></button>';
  row.querySelector('.track-ext').textContent = track.format;
  row.querySelector('.track-main').title = track.path;
  row.querySelector('.track-main').onclick = () => handle(transport(() => start(track)));
  row.querySelector('.track-main').onkeydown = event => {
    const target = {ArrowDown: track.index + 1, ArrowUp: track.index - 1, Home: 0, End: tracks.length - 1}[event.key];
    if (target === undefined) return;
    event.preventDefault();
    const next = tracks[Math.max(0, Math.min(tracks.length - 1, target))];
    reveal(next);
    rowFor.get(next)?.querySelector('.track-main').focus({preventScroll:true});
  };
  const remove = row.querySelector('.track-remove');
  icon(remove, 'x');
  remove.onclick = () => handle(transport(() => removeTrack(track)));
  rowFor.set(track, row);
  updateRow(track);
  return row;
}
function visibleRange() {
  const viewport = $('queue-area');
  const start = Math.max(0, Math.floor(viewport.scrollTop / rowHeight) - 3);
  return [Math.min(start, tracks.length), Math.min(tracks.length, start + Math.ceil(viewport.clientHeight / rowHeight) + 7)];
}
// Limit live elements to the viewport, independent of the number of audio files.
function renderWindow() {
  const list = $('tracks');
  const [start, end] = visibleRange();
  list.style.paddingTop = (start * rowHeight) + 'px';
  list.style.paddingBottom = ((tracks.length - end) * rowHeight) + 'px';
  for (const [track, row] of rowFor) {
    if (!hasTrack(track) || track.index < start || track.index >= end) {
      row.remove();
      rowFor.delete(track);
    }
  }
  let cursor = list.firstElementChild;
  for (let index = start; index < end; index++) {
    const track = tracks[index];
    const row = rowFor.get(track) || addRow(track);
    if (row !== cursor) list.insertBefore(row, cursor);
    row.setAttribute('aria-posinset', index + 1);
    row.setAttribute('aria-setsize', tracks.length);
    updateRow(track);
    cursor = row.nextElementSibling;
  }
}
function reveal(track) {
  if (!hasTrack(track)) return;
  const viewport = $('queue-area');
  const top = track.index * rowHeight;
  if (top < viewport.scrollTop) viewport.scrollTop = top;
  else if (top + rowHeight > viewport.scrollTop + viewport.clientHeight) viewport.scrollTop = top + rowHeight - viewport.clientHeight;
  renderWindow();
}
function viewportChanged() {
  if (viewportFrame) return;
  viewportFrame = requestAnimationFrame(() => {
    viewportFrame = 0;
    renderWindow();
    clearTimeout(viewportTimer);
    viewportTimer = setTimeout(() => handle(probeVisible()), 90);
  });
}
function queueSummary() {
  $('count').textContent = tracks.length;
  $('empty').hidden = !!tracks.length;
  $('save').disabled = !tracks.length;
  renderWindow();
  drawPlayer();
}

async function metadata(track) {
  if (track.metadata) return track.metadata;
  track.metadata = (async () => {
    try {
      const result = await api().Metadata(track.path);
      if (!hasTrack(track)) return;
      if (result?.title) track.title = result.title;
      if (result?.artist) track.artist = result.artist;
      if (result?.duration > 0) track.duration = result.duration;
      updateRow(track);
      if (current === track) drawPlayer();
    } catch { /* Playback reports decode errors. File names remain available without tags. */ }
  })();
  return track.metadata;
}
// Read tags on demand, one visible row at a time, even for a large folder.
let probeRunning = false, probeQueued = false;
async function probeVisible() {
  if (probeRunning) { probeQueued = true; return; }
  probeRunning = true;
  try {
    do {
      probeQueued = false;
      const [start, end] = visibleRange();
      const visible = tracks.slice(start, end);
      if (current) visible.unshift(current);
      for (const track of visible) {
        if (probeQueued) break;
        await metadata(track);
      }
    } while (probeQueued);
  } finally { probeRunning = false; }
}

function transport(action) {
  transportJobs++;
  revision++;
  const promise = transportTail.then(action).finally(() => {
    transportJobs--;
    if (!transportJobs && status === 'playing') schedulePoll();
  });
  transportTail = promise.catch(() => {});
  return promise;
}
function schedulePoll() {
  clearTimeout(pollTimer);
  if (status !== 'playing') return;
  const next = lines[nextLineIndex(position)];
  const delay = next ? Math.min(180, Math.max(15, (next.time - position) * 1000)) : 180;
  pollTimer = setTimeout(() => handle(poll()), delay);
}
// The native end-of-track event still arrives when background WebView timers are throttled.
function wakePlayback() {
  if (polling) { pollRequested = true; return; }
  clearTimeout(pollTimer);
  handle(poll());
}
async function poll() {
  const before = revision;
  if (polling || transportJobs || status !== 'playing') return;
  polling = true;
  try {
    const state = await api().Playback();
    if (before !== revision || transportJobs) return;
    position = state.position || 0;
    if (state.status === 'ended') {
      position = current?.duration || position;
      status = 'ended';
      drawPlayer(); updateRow(current);
      if (current.index + 1 < tracks.length || repeat) await transport(() => move(1));
    } else if (state.status === 'error') {
      status = 'error'; drawPlayer(); updateRow(current);
      report(state.error || tr('error'));
    } else if (state.status && state.status !== status) {
      status = state.status; drawPlayer(); updateRow(current);
    } else if (!seeking) {
      drawClock(position);
    }
  } catch (error) {
    if (before === revision) { status = 'error'; drawPlayer(); updateRow(current); report(error); }
  } finally {
    polling = false;
    if (pollRequested) { pollRequested = false; wakePlayback(); }
    else if (!transportJobs) schedulePoll();
  }
}
async function start(track, offset = 0, stayPaused = false) {
  if (!hasTrack(track)) return;
  const last = current;
  const changed = track !== last;
  current = track; position = offset; status = 'loading';
  if (changed) {
    lines = [];
    api().ReadLyrics(track.path).then(value => {
      if (current === track) { lines = value || []; drawPlayer(); }
    }).catch(error => { if (current === track) report(error); });
    handle(probeVisible());
  }
  if (last && changed) updateRow(last);
  drawPlayer(); updateRow(track);
  try {
    await api().Play(track.path, offset);
    if (stayPaused) await api().Pause();
    status = stayPaused ? 'paused' : 'playing';
  } catch (error) { status = 'error'; throw error; }
  finally { drawPlayer(); updateRow(track); }
}
async function toggle() {
  if (!tracks.length) return;
  if (status === 'playing') {
    await api().Pause();
    const state = await api().Playback();
    status = state.status || 'paused';
    position = state.position || 0;
    if (state.error) report(state.error);
  } else if (status === 'paused') {
    await api().Resume(); status = 'playing';
  } else return start(current || tracks[0]);
  drawPlayer(); updateRow(current);
}
async function move(step) {
  if (!tracks.length) return;
  let index = (current?.index ?? -1) + step;
  if (step < 0 && position > 3 && current) index = current.index;
  if (repeat) index = (index + tracks.length) % tracks.length;
  else index = Math.max(0, Math.min(tracks.length - 1, index));
  await start(tracks[index]);
  reveal(current);
}
async function removeTrack(track) {
  if (!hasTrack(track)) return;
  const index = track.index;
  const wasCurrent = track === current;
  const wasPlaying = status === 'playing';
  if (wasCurrent) await api().Stop();
  tracks.splice(index, 1);
  tracksByPath.delete(pathKey(track.path));
  if (wasCurrent) { current = null; status = 'stopped'; position = 0; lines = []; }
  for (let i = index; i < tracks.length; i++) tracks[i].index = i;
  queueSummary();
  if (wasCurrent && wasPlaying && tracks.length) await start(tracks[Math.min(index, tracks.length-1)]);
  handle(probeVisible());
}
function applyImport(result) {
  return transport(() => loadTracks(result));
}
async function loadTracks(result) {
  if (!result) return;
  if (result.replace && result.tracks?.length) {
    await api().Stop();
    tracks = [];
    tracksByPath.clear();
    current = null; position = 0; status = 'stopped'; lines = [];
    $('queue-area').scrollTop = 0;
  }
  for (const track of result.tracks || []) {
    const key = pathKey(track.path);
    if (tracksByPath.has(key)) continue;
    tracksByPath.set(key, track);
    track.index = tracks.length;
    tracks.push(track);
  }
  queueSummary();
  if (result.warnings?.length) {
    const warnings = result.warnings;
    notify(tr('skipped') + ' (' + warnings.length + ')\n' + warnings.slice(0, 3).join('\n'), true);
  }
  const entry = result.entry && tracksByPath.get(pathKey(result.entry));
  if (entry) {
    await start(entry);
    reveal(entry);
  }
  handle(probeVisible());
}

function savePreferences(changes) {
  Object.assign(settings, changes);
  const request = {...settings, formats:[...settings.formats]};
  const seq = ++settingsRevision;
  translate();
  const save = settingsTail.then(() => api().SaveSettings(request));
  settingsTail = save.catch(() => {});
  return save.then(result => {
    if (seq === settingsRevision && result) { settings = readSettings(result); translate(); }
  }).catch(async error => {
    if (seq === settingsRevision) {
      const persisted = await api().GetSettings();
      if (seq === settingsRevision) { settings = readSettings(persisted); translate(); }
    }
    throw error;
  });
}

async function setMini(enabled) {
  if (changingMode || enabled === mini) return;
  changingMode = true;
  try {
    await api().SetMiniMode(enabled);
    mini = enabled;
    document.body.classList.toggle('mini', enabled);
    $(enabled ? 'exit-mini' : 'enter-mini').focus({preventScroll:true});
    if (!enabled) viewportChanged();
  } finally { changingMode = false; }
}
async function openSettings() {
  if (mini) await setMini(false);
  if (!mini) $('settings').showModal();
}
function setup() {
  document.querySelectorAll('[data-icon]').forEach(el => icon(el, el.dataset.icon));
  const formatBox = $('formats');
  for (const format of supported) {
    const wrapper = document.createElement('label');
    wrapper.className = 'format-option';
    const box = document.createElement('input');
    box.type = 'checkbox'; box.value = format;
    wrapper.append(box, format.toUpperCase());
    formatBox.append(wrapper);
  }
  formatBox.onchange = () => handle(savePreferences({formats:Array.from(formatBox.querySelectorAll(':checked'), el => el.value)}));
  $('update-action').onclick = () => handle((async () => {
    $('update-action').disabled = true;
    try {
      if (updateState.status === 'ready') await api().RestartToUpdate();
      else await api().CheckForUpdate();
    } finally { receiveUpdate(await api().GetUpdateState()); }
  })());
  $('language').onchange = e => handle(savePreferences({language:e.target.value}));
  $('dark').onchange = e => handle(savePreferences({dark:e.target.checked}));
  $('floating-lyrics').onchange = e => handle(savePreferences({floatingLyrics:e.target.checked}));
  for (const input of $('subtitle-settings').querySelectorAll('[data-subtitle]')) {
    const key = input.dataset.subtitle;
    function value() {
      if (input.type === 'checkbox') return input.checked;
      if (input.type === 'range') return input.valueAsNumber;
      return input.value;
    }
    input.oninput = () => {
      subtitleDraft = {[key]:value()};
      drawSubtitleStyle();
    };
    input.onchange = () => {
      subtitleDraft = null;
      handle(savePreferences({subtitleStyle:{...settings.subtitleStyle, [key]:value()}}));
    };
  }
  $('auto-folder').onchange = e => handle(savePreferences({autoFolder:e.target.checked}));
  $('context-menu').onchange = e => handle(savePreferences({contextMenu:e.target.checked}));
  $('set-default').onclick = () => handle((async () => {
    const button = $('set-default');
    button.disabled = true;
    try {
      await settingsTail;
      await api().ApplyDefaults([...settings.formats]);
      notify(tr('applied'));
    } finally { button.disabled = !settings.formats.length; }
  })());
  $('settings-button').onclick = () => handle(openSettings());
  $('enter-mini').onclick = () => handle(setMini(true));
  $('exit-mini').onclick = () => handle(setMini(false));
  $('window-close').onclick = () => window.runtime.Quit();
  $('window-minimize').onclick = () => window.runtime.WindowMinimise();
  $('window-maximize').onclick = () => window.runtime.WindowToggleMaximise();
  document.querySelector('.app-header').ondblclick = event => {
    if (!mini && !event.target.closest('button')) window.runtime.WindowToggleMaximise();
  };
  $('close-settings').onclick = () => $('settings').close();
  $('settings').addEventListener('close', () => {
    subtitleDraft = null;
    drawSubtitleStyle();
    if ($('settings').contains($('message'))) { $('message').hidden = true; document.body.append($('message')); }
    $('settings-button').focus();
  });
  $('settings').onclick = e => {
    if (e.target !== $('settings')) return;
    const r = $('settings').getBoundingClientRect();
    if (e.clientX < r.left || e.clientX > r.right || e.clientY < r.top || e.clientY > r.bottom) $('settings').close();
  };
  $('dismiss').onclick = () => { $('message').hidden = true; };
  $('add').onclick = () => handle(api().OpenFiles().then(applyImport));
  $('save').onclick = () => handle(api().SavePlaylist(tracks.map(track => track.path)).then(saved => { if (saved) notify(tr('saved')); }));
  $('play').onclick = () => handle(transport(toggle));
  $('previous').onclick = () => handle(transport(() => move(-1)));
  $('next').onclick = () => handle(transport(() => move(1)));
  $('repeat').onclick = () => { repeat = !repeat; drawPlayer(); };
  $('seek').oninput = e => { seeking = true; drawClock(Number(e.target.value)); };
  $('seek').onchange = e => {
    const offset = Number(e.target.value);
    seeking = false;
    handle(transport(() => start(current, offset, status !== 'playing')));
  };
  $('seek').onblur = () => { seeking = false; drawPlayer(); };
  $('volume').oninput = e => { settings.volume = Number(e.target.value)/100; showVolume(); clearTimeout(volumeTimer); volumeTimer = setTimeout(() => handle(api().SetVolume(settings.volume)), 30); };
  $('volume').onchange = () => { clearTimeout(volumeTimer); handle(api().SetVolume(settings.volume)); handle(savePreferences({volume:settings.volume})); };
  $('mute').onclick = () => {
    clearTimeout(volumeTimer);
    if (settings.volume) { previousVolume = settings.volume; settings.volume = 0; }
    else settings.volume = previousVolume || .8;
    showVolume(); handle(api().SetVolume(settings.volume)); handle(savePreferences({volume:settings.volume}));
  };
  $('queue-area').addEventListener('scroll', viewportChanged, {passive:true});
  new ResizeObserver(viewportChanged).observe($('queue-area'));
  document.addEventListener('keydown', e => {
    if ($('settings').open || e.repeat) return;
    const key = e.key.toLowerCase();
    if ((e.metaKey || e.ctrlKey) && e.shiftKey && key === 'm') {
      e.preventDefault(); handle(setMini(!mini));
    } else if ((e.metaKey || e.ctrlKey) && (key === 'o' || key === 's' || key === ',')) {
      e.preventDefault(); $(key === 'o' ? 'add' : key === 's' ? 'save' : 'settings-button').click();
    } else if (key === ' ' && !e.target.closest('input,button,select')) {
      e.preventDefault(); $('play').click();
    }
  });
  translate(); queueSummary();
}
async function init() {
  setup();
  if (!window.go?.main?.App) { notify(tr('unavailable'), true); return; }
  settings = readSettings(await api().GetSettings());
  translate();
  const openPaths = paths => { if (Array.isArray(paths) && paths.length) handle(api().ImportPaths(paths).then(applyImport)); };
  window.runtime?.EventsOn('open-paths', openPaths);
  window.runtime?.EventsOn('update-state', receiveUpdate);
  handle(api().GetUpdateState().then(receiveUpdate));
  window.runtime?.EventsOn('playback-ended', wakePlayback);
  window.runtime?.OnFileDrop?.((_x, _y, paths) => openPaths(paths), false);
  openPaths(await api().PendingPaths());
}
handle(init());
