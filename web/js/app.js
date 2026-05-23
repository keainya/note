/* ===== 简易 SPA 框架 ===== */
const App = {
	state: { user: null, tags: [], currentTag: null, currentView: 'list' },

	async init() {
		const res = await api('/api/auth/me');
		if (res.code === 0) {
			this.state.user = res.data;
			this.loadTags();
			this.route();
		} else {
			this.renderLogin();
		}
	},

	/* ----- 路由 ----- */
	route() {
		const path = location.hash.slice(1) || '/';
		if (path === '/') this.showNoteList();
		else if (path === '/notes/new') this.showNoteEditor();
		else if (path.startsWith('/notes/') && path.endsWith('/edit')) this.showNoteEditor(path.split('/')[2]);
		else if (path.startsWith('/notes/')) this.showNoteDetail(path.split('/')[1]);
		else if (path === '/trash') this.showTrash();
		else this.showNoteList();
	},

	/* ----- API ----- */
	async loadTags() {
		const res = await api('/api/tags?with_count=true');
		if (res.code === 0) this.state.tags = res.data;
	},

	/* ==========================
	   Login Page
	   ========================== */
	renderLogin() {
		$('app', h('div', { class: 'login-page' },
			h('div', { class: 'login-card' },
				h('h1', null, '📝 笔记系统'),
				h('p', null, '通过 Account 服务登录，安全地管理你的笔记'),
				h('a', { class: 'btn btn-primary', href: '/api/auth/login' }, '通过 Account 登录')
			)
		));
	},

	/* ==========================
	   App Shell (已登录)
	   ========================== */
	renderShell(mainContent) {
		const { user, tags, currentTag } = this.state;
		const activeTag = currentTag || 'all';

		$('app', h('div', { class: 'app' },
			// 侧边栏
			h('nav', { class: 'sidebar' },
				h('div', { class: 'sidebar-logo' }, '📝 笔记'),
				h('div', { class: 'sidebar-nav' },
					h('a', { href: '#/', class: activeTag === 'all' && this.state.currentView === 'list' ? 'active' : '', onclick: e => { e.preventDefault(); this.state.currentTag = null; this.state.currentView = 'list'; this.showNoteList(); } }, '📋 全部笔记'),
					h('a', { href: '#/trash', class: this.state.currentView === 'trash' ? 'active' : '', onclick: e => { e.preventDefault(); this.state.currentView = 'trash'; this.showTrash(); } }, '🗑 回收站'),
					h('div', { class: 'sidebar-divider' }),
					h('div', { class: 'sidebar-tags-header' },
						h('span', null, '标签'),
						h('button', { title: '管理标签', onclick: () => this.showTagManager() }, '⚙')
					),
					...tags.map(t => h('div', {
						class: 'sidebar-tag' + (activeTag === t.id ? ' active' : ''),
						onclick: () => { this.state.currentTag = t.id; this.state.currentView = 'list'; this.showNoteList(); }
					},
						h('span', { class: 'dot', style: `background:${t.color}` }),
						h('span', { class: 'tag-name' }, t.name),
						h('span', { class: 'tag-count' }, t.note_count)
					))
				)
			),
			// 主区域
			h('div', { class: 'main' },
				h('header', { class: 'header' },
					h('h2', null, activeTag === 'all' || !activeTag ? '全部笔记' : `# ${tags.find(t => t.id === activeTag)?.name || ''}`),
					h('div', { class: 'header-right' },
						h('span', { class: 'username' }, user.username),
						h('button', { class: 'btn btn-outline btn-sm', onclick: () => this.logout() }, '登出')
					)
				),
				h('div', { class: 'content', id: 'main-content' }, mainContent)
			),
			// FAB
			this.state.currentView !== 'trash' ? h('button', { class: 'fab', title: '新建笔记', onclick: () => { location.hash = '#/notes/new'; this.showNoteEditor(); } }, '+') : null
		));

		// 监听 hash 变化
		window.onhashchange = () => this.route();
	},

	/* ==========================
	   Note List
	   ========================== */
	async showNoteList(ctx = {}) {
		this.state.currentView = 'list';
		const page = ctx.page || 1;
		const keyword = ctx.keyword || '';
		const tagID = ctx.tagID || this.state.currentTag || '';

		let url = `/api/notes?page=${page}&page_size=20`;
		if (tagID) url += `&tag_id=${tagID}`;
		if (keyword) url += `&keyword=${encodeURIComponent(keyword)}`;

		const res = await api(url);
		if (res.code !== 0) { this.renderShell(h('div', { class: 'empty-state' }, h('p', null, '加载失败'))); return; }

		const { items, total } = res.data;
		const totalPages = Math.ceil(total / 20);

		const content = h('div', null,
			h('div', { class: 'search-bar' },
				h('input', { type: 'text', placeholder: '搜索笔记...', value: keyword, oninput: e => {
					clearTimeout(this._searchTimer);
					this._searchTimer = setTimeout(() => this.showNoteList({ page: 1, keyword: e.target.value, tagID }), 300);
				}})
			),
			items.length === 0
				? h('div', { class: 'empty-state' },
					h('div', { class: 'icon' }, '📭'),
					h('p', null, keyword ? '没有找到匹配的笔记' : '还没有笔记，点击右下角 + 创建')
				)
				: h('div', { class: 'note-cards' },
					...items.map(n => h('div', { class: 'note-card', onclick: () => { location.hash = `#/notes/${n.id}`; this.showNoteDetail(n.id); } },
						h('div', { class: 'note-title' }, n.title),
						h('div', { class: 'note-summary' }, n.summary || '(空内容)'),
						h('div', { class: 'note-meta' },
							h('div', { class: 'note-tags' }, ...(n.tags || []).map(t => h('span', { class: 'note-tag', style: `background:${t.color}` }, t.name))),
							h('span', null, formatTime(n.updated_at))
						)
					))
				),
			totalPages > 1 ? h('div', { class: 'pagination' },
				h('button', { disabled: page <= 1, onclick: () => this.showNoteList({ page: page - 1, keyword, tagID }) }, '‹'),
				...paginate(page, totalPages).map(p => typeof p === 'number'
					? h('button', { class: p === page ? 'active' : '', onclick: () => this.showNoteList({ page: p, keyword, tagID }) }, p)
					: h('span', null, '...')
				),
				h('button', { disabled: page >= totalPages, onclick: () => this.showNoteList({ page: page + 1, keyword, tagID }) }, '›')
			) : null
		);

		this.renderShell(content);
	},

	/* ==========================
	   Note Editor (create/edit)
	   ========================== */
	async showNoteEditor(noteID) {
		this.state.currentView = 'editor';
		const { tags } = this.state;

		let note = { title: '', content: '', tags: [] };

		if (noteID) {
			const res = await api(`/api/notes/${noteID}`);
			if (res.code !== 0) { showToast('笔记不存在', 'error'); location.hash = '#/'; return; }
			note = res.data;
		}

		const selectedTagIDs = note.tags ? note.tags.map(t => t.id) : [];
		let selSet = new Set(selectedTagIDs);

		const renderEditor = () => {
			const titleEl = document.getElementById('note-title');
			const contentEl = document.getElementById('note-content');
			const tagContainer = document.getElementById('tag-selector');

			if (!titleEl) return; // 防止重入

			// 更新标签选择器
			tagContainer.innerHTML = '';
			tags.forEach(t => {
				const chip = h('span', {
					class: 'chip' + (selSet.has(t.id) ? ' selected' : ''),
					onclick: () => { selSet.has(t.id) ? selSet.delete(t.id) : selSet.add(t.id); renderEditor(); }
				}, t.name);
				tagContainer.appendChild(chip);
			});
		};

		const content = h('div', { class: 'editor' },
			h('input', { type: 'text', class: 'title-input', id: 'note-title', placeholder: '笔记标题', value: note.title }),
			h('div', { class: 'tag-selector', id: 'tag-selector' }),
			h('textarea', { class: 'content-area', id: 'note-content', placeholder: '写点什么... (支持 Markdown)' }, note.content),
			h('div', { class: 'editor-actions' },
				h('button', { class: 'btn btn-primary', id: 'btn-save', onclick: async () => {
					const title = document.getElementById('note-title').value.trim();
					const content = document.getElementById('note-content').value;
					if (!title) { showToast('请输入标题', 'error'); return; }

					const tagIDs = [...selSet];
					const body = { title, content, tag_ids: tagIDs };
					const method = noteID ? 'PUT' : 'POST';
					const url = noteID ? `/api/notes/${noteID}` : '/api/notes';

					const res = await api(url, { method, body: JSON.stringify(body) });
					if (res.code === 0) {
						this.loadTags();
						showToast(noteID ? '已保存' : '已创建', 'success');
						location.hash = '#/';
						this.showNoteList();
					} else {
						showToast(res.msg, 'error');
					}
				}}, noteID ? '保存' : '创建'),
				h('button', { class: 'btn btn-outline', onclick: () => { history.back(); location.hash = '#/'; this.showNoteList(); } }, '取消')
			)
		);

		this.renderShell(content);
		setTimeout(renderEditor, 10);
	},

	/* ==========================
	   Note Detail
	   ========================== */
	async showNoteDetail(noteID) {
		this.state.currentView = 'detail';
		const res = await api(`/api/notes/${noteID}`);
		if (res.code !== 0) { showToast('笔记不存在', 'error'); location.hash = '#/'; this.showNoteList(); return; }

		const note = res.data;

		const content = h('div', { class: 'note-detail' },
			h('div', { class: 'detail-title' }, note.title),
			h('div', { class: 'detail-meta' }, `更新于 ${formatTime(note.updated_at)}`),
			h('div', { class: 'detail-tags' }, ...(note.tags || []).map(t => h('span', { class: 'note-tag', style: `background:${t.color}` }, t.name))),
			h('div', { class: 'detail-content' }, note.content || '(空内容)'),
			h('div', { class: 'detail-actions' },
				h('button', { class: 'btn btn-primary', onclick: () => { location.hash = `#/notes/${noteID}/edit`; this.showNoteEditor(noteID); } }, '编辑'),
				h('button', { class: 'btn btn-danger', onclick: () => this.confirmDelete(noteID) }, '删除'),
				h('button', { class: 'btn btn-outline', onclick: () => { location.hash = '#/'; this.showNoteList(); } }, '返回')
			)
		);

		this.renderShell(content);
	},

	/* ==========================
	   Trash
	   ========================== */
	async showTrash() {
		this.state.currentView = 'trash';
		this.state.currentTag = null;
		location.hash = '#/trash';

		const res = await api('/api/notes?trash=true');
		if (res.code !== 0) { this.renderShell(h('div', { class: 'empty-state' }, h('p', null, '加载失败'))); return; }

		const { items } = res.data;

		const content = items.length === 0
			? h('div', { class: 'empty-state' }, h('div', { class: 'icon' }, '🗑'), h('p', null, '回收站为空'))
			: h('div', { class: 'note-cards' },
				...items.map(n => h('div', { class: 'note-card note-deleted' },
					h('div', { class: 'note-title' }, n.title),
					h('div', { class: 'note-summary' }, n.summary || '(空内容)'),
					h('div', { class: 'note-meta' },
						h('span', null, `删除于 ${formatTime(n.deleted_at)}`),
						h('button', { class: 'btn btn-outline btn-sm', style: 'margin-left:auto;', onclick: async (e) => { e.stopPropagation(); await api(`/api/notes/${n.id}/restore`, { method: 'POST' }); this.loadTags(); this.showTrash(); showToast('已恢复', 'success'); } }, '恢复')
					)
				))
			);

		this.renderShell(content);
	},

	/* ==========================
	   Tag Manager Modal
	   ========================== */
	showTagManager() {
		const overlay = h('div', { class: 'modal-overlay', onclick: e => { if (e.target === overlay) overlay.remove(); } });
		const modal = h('div', { class: 'modal' });

		const renderTags = async () => {
			await this.loadTags();
			modal.innerHTML = '';
			modal.appendChild(h('h3', null, '标签管理'));

			const list = h('div', null);
			this.state.tags.forEach(t => {
				list.appendChild(h('div', { class: 'tag-manage-item' },
					h('span', { class: 'dot', style: `background:${t.color}` }),
					h('span', { class: 'name' }, `${t.name} (${t.note_count})`),
					h('span', { class: 'actions' },
						h('button', { title: '编辑', onclick: () => this.showTagEdit(t) }, '✏'),
						h('button', { title: '删除', onclick: () => this.confirmTagDelete(t) }, '🗑')
					)
				));
			});

			modal.appendChild(list);
			modal.appendChild(h('div', { class: 'modal-actions' },
				h('button', { class: 'btn btn-primary btn-sm', onclick: () => this.showTagEdit() }, '+ 新建标签'),
				h('button', { class: 'btn btn-outline btn-sm', onclick: () => overlay.remove() }, '关闭')
			));
		};

		renderTags();
		modal.appendChild(h('p', null, '加载中...'));
		overlay.appendChild(modal);
		document.body.appendChild(overlay);
	},

	showTagEdit(tag) {
		const overlay = h('div', { class: 'modal-overlay', onclick: e => { if (e.target === overlay) overlay.remove(); } });
		const modal = h('div', { class: 'modal' },
			h('h3', null, tag ? '编辑标签' : '新建标签'),
			h('div', { class: 'form-group' },
				h('label', null, '名称'),
				h('input', { type: 'text', id: 'tag-name', value: tag ? tag.name : '', placeholder: '标签名' })
			),
			h('div', { class: 'form-group' },
				h('label', null, '颜色'),
				h('input', { type: 'color', id: 'tag-color', value: tag ? tag.color : '#3B82F6' })
			),
			h('div', { class: 'modal-actions' },
				h('button', { class: 'btn btn-primary btn-sm', onclick: async () => {
					const name = document.getElementById('tag-name').value.trim();
					const color = document.getElementById('tag-color').value;
					if (!name) { showToast('请输入标签名', 'error'); return; }
					const body = { name, color };
					const method = tag ? 'PUT' : 'POST';
					const url = tag ? `/api/tags/${tag.id}` : '/api/tags';
					const res = await api(url, { method, body: JSON.stringify(body) });
					if (res.code === 0) {
						showToast(tag ? '已更新' : '已创建', 'success');
						this.loadTags();
						overlay.remove();
						// 刷新标签管理员或主界面
						if (document.querySelector('.modal-overlay')) { this.showTagManager(); }
						else { this.showNoteList(); }
					} else {
						showToast(res.msg, 'error');
					}
				}}, '保存'),
				h('button', { class: 'btn btn-outline btn-sm', onclick: () => overlay.remove() }, '取消')
			)
		);
		overlay.appendChild(modal);
		document.body.appendChild(overlay);
	},

	async confirmTagDelete(tag) {
		this.confirm(`确定删除标签「${tag.name}」？关联的笔记不会被删除`, async () => {
			const res = await api(`/api/tags/${tag.id}`, { method: 'DELETE' });
			if (res.code === 0) {
				showToast('已删除', 'success');
				this.loadTags();
				this.showTagManager();
			} else {
				showToast(res.msg, 'error');
			}
		});
	},

	async confirmDelete(noteID) {
		this.confirm('确定删除这条笔记？你可以在回收站中恢复', async () => {
			const res = await api(`/api/notes/${noteID}`, { method: 'DELETE' });
			if (res.code === 0) {
				showToast('已删除', 'success');
				this.loadTags();
				location.hash = '#/';
				this.showNoteList();
			} else {
				showToast(res.msg, 'error');
			}
		});
	},

	confirm(msg, onOk) {
		const overlay = h('div', { class: 'modal-overlay', onclick: e => { if (e.target === overlay) overlay.remove(); } });
		const modal = h('div', { class: 'modal' },
			h('h3', null, '确认操作'),
			h('p', { class: 'confirm-text' }, msg),
			h('div', { class: 'modal-actions' },
				h('button', { class: 'btn btn-danger btn-sm', onclick: () => { overlay.remove(); onOk(); } }, '确定'),
				h('button', { class: 'btn btn-outline btn-sm', onclick: () => overlay.remove() }, '取消')
			)
		);
		overlay.appendChild(modal);
		document.body.appendChild(overlay);
	},

	async logout() {
		await api('/api/auth/logout', { method: 'POST' });
		this.state.user = null;
		location.hash = '';
		location.reload();
	}
};

/* ===== 工具函数 ===== */
function $(id, children) {
	const el = document.getElementById(id);
	el.innerHTML = '';
	if (typeof children === 'string') { el.innerHTML = children; }
	else { el.appendChild(children); }
}

function h(tag, attrs, ...children) {
	if (typeof attrs !== 'object' || attrs === null || attrs instanceof Node) { children.unshift(attrs); attrs = {}; }
	const el = document.createElement(tag);
	for (const [k, v] of Object.entries(attrs || {})) {
		if (k === 'class') el.className = v;
		else if (k.startsWith('on')) el.addEventListener(k.slice(2), v);
		else if (k === 'style' && typeof v === 'string') el.style.cssText = v;
		else if (k === 'htmlFor') el.setAttribute('for', v);
		else el.setAttribute(k, v);
	}
	for (const c of children.flat(Infinity)) {
		if (c === null || c === undefined) continue;
		el.appendChild(typeof c === 'string' ? document.createTextNode(c) : c);
	}
	return el;
}

async function api(path, opts = {}) {
	const headers = opts.headers || {};
	if (opts.body && typeof opts.body === 'string') {
		headers['Content-Type'] = 'application/json';
	}
	const res = await fetch(path, { ...opts, headers });
	return res.json();
}

function formatTime(t) {
	if (!t) return '';
	const d = new Date(t);
	const pad = n => String(n).padStart(2, '0');
	return `${d.getFullYear()}-${pad(d.getMonth()+1)}-${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}`;
}

function paginate(current, total) {
	const pages = [];
	if (total <= 7) { for (let i = 1; i <= total; i++) pages.push(i); return pages; }
	pages.push(1);
	if (current > 3) pages.push('...');
	for (let i = Math.max(2, current - 1); i <= Math.min(total - 1, current + 1); i++) pages.push(i);
	if (current < total - 2) pages.push('...');
	pages.push(total);
	return pages;
}

let toastTimer = null;
function showToast(msg, type = 'success') {
	const existing = document.querySelector('.toast');
	if (existing) existing.remove();
	clearTimeout(toastTimer);
	const el = h('div', { class: `toast toast-${type}` }, msg);
	document.body.appendChild(el);
	toastTimer = setTimeout(() => el.remove(), 2500);
}

/* ===== 启动 ===== */
App.init();
