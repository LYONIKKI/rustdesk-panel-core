let usuariosCache = [];
let categoriasDisponibles = [];

const swalUsrDark = {
    background: '#111827',
    color: '#f9fafb'
};

document.addEventListener('DOMContentLoaded', async () => {
    await Promise.all([cargarCatalogoOpciones(), cargarUsuarios()]);
});

async function cargarCatalogoOpciones() {
    try {
        const res = await fetch('/api/admin/categorias');
        const data = await res.json();
        if (res.ok && data.status === 'ok') {
            categoriasDisponibles = Array.isArray(data.categorias) ? data.categorias : [];
        }
    } catch (e) {
        console.error('Error cargando opciones:', e);
    }
}

async function cargarUsuarios() {
    const tbody = document.getElementById('tabla-usuarios-body');
    if (!tbody) return;

    try {
        const res = await fetch('/api/admin/usuarios');
        const data = await res.json();

        if (!res.ok || data.status !== 'ok') {
            throw new Error(data.message || 'No se pudieron cargar los usuarios');
        }

        usuariosCache = Array.isArray(data.usuarios) ? data.usuarios : [];
        renderizarUsuarios();
    } catch (err) {
        tbody.innerHTML = `
            <tr>
                <td colspan="7" class="p-8 text-center text-red-400">
                    <i class="fas fa-exclamation-triangle mr-2"></i>${escHtml(err.message)}
                </td>
            </tr>`;
    }
}

function badgeRol(rol) {
    const r = (rol || 'SOPORTE').toUpperCase();
    if (r === 'SUPERADMIN') {
        return `<span class="px-2 py-0.5 rounded text-[10px] font-bold bg-red-500/20 text-red-300 border border-red-500/40">SUPERADMIN</span>`;
    }
    if (r === 'ADMIN') {
        return `<span class="px-2 py-0.5 rounded text-[10px] font-bold bg-purple-500/20 text-purple-300 border border-purple-500/40">ADMIN</span>`;
    }
    return `<span class="px-2 py-0.5 rounded text-[10px] font-bold bg-blue-500/20 text-blue-300 border border-blue-500/40">SOPORTE</span>`;
}

function renderizarUsuarios() {
    const tbody = document.getElementById('tabla-usuarios-body');
    const badgeTotal = document.getElementById('badge-total-usuarios');
    if (!tbody) return;

    const filtroRol = (document.getElementById('filtro-rol-usr')?.value || 'TODOS').toUpperCase();
    const query = (document.getElementById('buscar-usuario')?.value || '').trim().toLowerCase();

    const filtrados = usuariosCache.filter(u => {
        const rolUsr = (u.rol || 'SOPORTE').toUpperCase();
        const pasaRol = (filtroRol === 'TODOS' || rolUsr === filtroRol);
        const texto = `${u.username || ''} ${u.dni || ''} ${u.nombre_completo || ''} ${u.cargo || ''} ${u.telefono_wsp || ''} ${u.celular || ''} ${u.correo || ''} ${u.categorias_txt || ''}`.toLowerCase();
        const pasaTexto = (!query || texto.includes(query));
        return pasaRol && pasaTexto;
    });

    if (badgeTotal) {
        badgeTotal.textContent = `Total: ${filtrados.length}`;
    }

    if (filtrados.length === 0) {
        tbody.innerHTML = `
            <tr>
                <td colspan="7" class="p-8 text-center text-gray-500">
                    No se encontraron usuarios con ese criterio.
                </td>
            </tr>`;
        return;
    }

    tbody.innerHTML = filtrados.map(u => {
        const estadoBadge = u.activo
            ? `<span class="px-2 py-0.5 rounded-full text-[10px] font-bold bg-green-500/20 text-green-300 border border-green-500/40">Activo</span>`
            : `<span class="px-2 py-0.5 rounded-full text-[10px] font-bold bg-gray-700 text-gray-300 border border-gray-600">Inactivo</span>`;

        const asignadosHtml = (Array.isArray(u.asignaciones_det) && u.asignaciones_det.length > 0)
            ? u.asignaciones_det.map(a =>
                `<span class="inline-block mr-1 mb-1 px-2 py-0.5 rounded text-[10px] font-semibold bg-cyan-500/15 text-cyan-300 border border-cyan-500/30">${escHtml(a.categoria_nombre)}</span>`
              ).join('')
            : `<span class="text-gray-500 italic text-[11px]">Sin asignar</span>`;

        return `
            <tr class="hover:bg-gray-800/50 transition">
                <td class="p-3">
                    <div class="font-mono font-bold text-amber-300">${escHtml(u.username)}</div>
                    <div class="text-[11px] text-gray-400 font-mono">DNI: ${escHtml(u.dni || '--')}</div>
                </td>
                <td class="p-3">
                    <div class="font-semibold text-white">${escHtml(u.nombre_completo)}</div>
                    <div class="text-[11px] text-amber-400/90">${escHtml(u.cargo || 'Sin cargo especificado')}</div>
                </td>
                <td class="p-3 text-[11px] space-y-0.5">
                    <div class="text-sky-300 font-mono"><i class="fas fa-paper-plane mr-1"></i>TG: ${escHtml(u.telefono_wsp || '--')}</div>
                    <div class="text-gray-300 font-mono"><i class="fas fa-phone mr-1 text-gray-500"></i>${escHtml(u.celular || '--')}</div>
                    <div class="text-gray-400 truncate max-w-[200px]"><i class="fas fa-envelope mr-1 text-gray-500"></i>${escHtml(u.correo || '--')}</div>
                </td>
                <td class="p-3 text-center whitespace-nowrap">${badgeRol(u.rol)}</td>
                <td class="p-3 max-w-xs">${asignadosHtml}</td>
                <td class="p-3 text-center whitespace-nowrap">${estadoBadge}</td>
                <td class="p-3 text-right whitespace-nowrap space-x-1.5">
                    <button onclick="abrirModalAsignarPorId(${u.id})" title="Unir / Asignar Sistemas y Soporte" class="px-2.5 py-1.5 bg-cyan-600 hover:bg-cyan-500 text-white rounded text-xs transition cursor-pointer">
                        <i class="fas fa-link"></i>
                    </button>
                    <button onclick="abrirModalEditarUsuario(${u.id})" title="Editar Usuario" class="px-2.5 py-1.5 bg-yellow-600 hover:bg-yellow-500 text-white rounded text-xs transition cursor-pointer">
                        <i class="fas fa-edit"></i>
                    </button>
                    <button onclick="eliminarUsuario(${u.id}, '${escAttr(u.nombre_completo)}')" title="Eliminar Usuario" class="px-2.5 py-1.5 bg-red-600 hover:bg-red-500 text-white rounded text-xs transition cursor-pointer">
                        <i class="fas fa-trash-alt"></i>
                    </button>
                </td>
            </tr>`;
    }).join('');
}

function renderChecksIniciales(seleccionados = []) {
    const cont = document.getElementById('lista-checks-iniciales');
    if (!cont) return;

    if (categoriasDisponibles.length === 0) {
        cont.innerHTML = `<p class="text-gray-500 text-[11px] col-span-2">No hay opciones registradas en el catálogo.</p>`;
        return;
    }

    const setSel = new Set(seleccionados.map(Number));
    cont.innerHTML = categoriasDisponibles.map(cat => {
        const checked = setSel.has(Number(cat.id)) ? 'checked' : '';
        return `
            <label class="flex items-center gap-2 text-[11px] text-gray-200 cursor-pointer hover:bg-gray-800/60 p-1 rounded">
                <input type="checkbox" class="chk-cat-inicial w-3.5 h-3.5 accent-amber-500" value="${cat.id}" ${checked}>
                <span class="truncate">${escHtml(cat.nombre)}</span>
            </label>`;
    }).join('');
}

// ============================================================================
// MODAL CREAR USUARIO (independiente)
// ============================================================================

async function abrirModalCrearUsuario() {
    if (categoriasDisponibles.length === 0) {
        await cargarCatalogoOpciones();
    }
    document.getElementById('form-crear-usuario').reset();
    document.getElementById('crear-usr-activo').checked = true;
    renderChecksIniciales([]);
    document.getElementById('modal-crear-usuario').classList.remove('hidden');
    setTimeout(() => document.getElementById('crear-usr-username')?.focus(), 80);
}

function cerrarModalCrearUsuario() {
    document.getElementById('modal-crear-usuario').classList.add('hidden');
}

async function crearUsuario(e) {
    e.preventDefault();

    const categoriaIDs = Array.from(document.querySelectorAll('.chk-cat-inicial:checked'))
        .map(el => parseInt(el.value, 10));

    const payload = {
        username: document.getElementById('crear-usr-username').value.trim(),
        dni: document.getElementById('crear-usr-dni').value.trim(),
        nombre_completo: document.getElementById('crear-usr-nombre').value.trim(),
        cargo: document.getElementById('crear-usr-cargo').value.trim(),
        telefono_wsp: document.getElementById('crear-usr-tg').value.trim(),
        celular: document.getElementById('crear-usr-celular').value.trim(),
        correo: document.getElementById('crear-usr-correo').value.trim(),
        rol: document.getElementById('crear-usr-rol').value,
        password: document.getElementById('crear-usr-password').value,
        activo: document.getElementById('crear-usr-activo').checked,
        categoria_ids: categoriaIDs
    };

    const res = await fetch('/api/admin/usuarios', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(payload)
    });
    const data = await res.json();

    if (data.status === 'ok') {
        cerrarModalCrearUsuario();
        Swal.fire({ ...swalUsrDark, icon: 'success', title: 'Creado', text: data.message, timer: 1200, showConfirmButton: false });
        cargarUsuarios();
    } else {
        Swal.fire({ ...swalUsrDark, icon: 'error', title: 'Atención', text: data.message || 'No se pudo crear el usuario' });
    }
}

// ============================================================================
// MODAL EDITAR USUARIO (independiente)
// ============================================================================

function abrirModalEditarUsuario(userId) {
    const usr = usuariosCache.find(u => Number(u.id) === Number(userId));
    if (!usr) return;

    document.getElementById('form-editar-usuario').reset();
    document.getElementById('edit-usr-id').value = usr.id;
    document.getElementById('edit-usr-username').value = usr.username || '';
    document.getElementById('edit-usr-dni').value = usr.dni || '';
    document.getElementById('edit-usr-nombre').value = usr.nombre_completo || '';
    document.getElementById('edit-usr-cargo').value = usr.cargo || '';
    document.getElementById('edit-usr-tg').value = usr.telefono_wsp || '';
    document.getElementById('edit-usr-celular').value = usr.celular || '';
    document.getElementById('edit-usr-correo').value = usr.correo || '';
    document.getElementById('edit-usr-rol').value = usr.rol || 'SOPORTE';
    document.getElementById('edit-usr-password').value = '';
    document.getElementById('edit-usr-activo').checked = Boolean(usr.activo);

    document.getElementById('modal-editar-usuario').classList.remove('hidden');
    setTimeout(() => document.getElementById('edit-usr-nombre')?.focus(), 80);
}

function cerrarModalEditarUsuario() {
    document.getElementById('modal-editar-usuario').classList.add('hidden');
}

async function actualizarUsuario(e) {
    e.preventDefault();

    const id = document.getElementById('edit-usr-id').value.trim();
    const payload = {
        dni: document.getElementById('edit-usr-dni').value.trim(),
        nombre_completo: document.getElementById('edit-usr-nombre').value.trim(),
        cargo: document.getElementById('edit-usr-cargo').value.trim(),
        telefono_wsp: document.getElementById('edit-usr-tg').value.trim(),
        celular: document.getElementById('edit-usr-celular').value.trim(),
        correo: document.getElementById('edit-usr-correo').value.trim(),
        rol: document.getElementById('edit-usr-rol').value,
        password: document.getElementById('edit-usr-password').value,
        activo: document.getElementById('edit-usr-activo').checked
    };

    const res = await fetch(`/api/admin/usuarios/${encodeURIComponent(id)}`, {
        method: 'PUT',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(payload)
    });
    const data = await res.json();

    if (data.status === 'ok') {
        cerrarModalEditarUsuario();
        Swal.fire({ ...swalUsrDark, icon: 'success', title: 'Actualizado', text: data.message, timer: 1200, showConfirmButton: false });
        cargarUsuarios();
    } else {
        Swal.fire({ ...swalUsrDark, icon: 'error', title: 'Atención', text: data.message || 'No se pudo actualizar el usuario' });
    }
}

function eliminarUsuario(id, nombre) {
    Swal.fire({
        ...swalUsrDark,
        title: '¿Eliminar usuario?',
        text: `Se eliminará a "${nombre}" del sistema.`,
        icon: 'warning',
        showCancelButton: true,
        confirmButtonColor: '#dc2626',
        cancelButtonColor: '#374151',
        confirmButtonText: 'Sí, eliminar',
        cancelButtonText: 'Cancelar'
    }).then(async (result) => {
        if (!result.isConfirmed) return;

        const res = await fetch(`/api/admin/usuarios/${encodeURIComponent(id)}`, { method: 'DELETE' });
        const data = await res.json();

        if (data.status === 'ok') {
            Swal.fire({ ...swalUsrDark, icon: 'success', title: 'Eliminado', text: data.message, timer: 1100, showConfirmButton: false });
            cargarUsuarios();
        } else {
            Swal.fire({ ...swalUsrDark, icon: 'error', title: 'Error', text: data.message || 'No se pudo eliminar' });
        }
    });
}

// ============================================================================
// MÓDULO DE UNIÓN / ASIGNACIÓN USUARIO <-> SISTEMAS Y SOPORTE
// ============================================================================

async function abrirModalAsignarPorId(userId) {
    if (categoriasDisponibles.length === 0) {
        await cargarCatalogoOpciones();
    }

    const usr = usuariosCache.find(u => Number(u.id) === Number(userId));
    if (!usr) return;

    document.getElementById('asig-user-id').value = usr.id;
    document.getElementById('subtitulo-asignar').textContent =
        `Usuario: ${usr.nombre_completo} (${usr.username}) | TG: ${usr.telefono_wsp || 'sin TG'} | Gmail: ${usr.correo || 'sin correo'}`;

    const mapaAsig = new Map();
    if (Array.isArray(usr.asignaciones_det)) {
        usr.asignaciones_det.forEach(d => mapaAsig.set(Number(d.categoria_id), d));
    }

    const tbody = document.getElementById('tabla-asignaciones-body');
    if (categoriasDisponibles.length === 0) {
        tbody.innerHTML = `<tr><td colspan="5" class="p-6 text-center text-gray-500">Crea primero opciones o sistemas en "Opciones de Soporte".</td></tr>`;
    } else {
        tbody.innerHTML = categoriasDisponibles.map(cat => {
            const actual = mapaAsig.get(Number(cat.id));
            const isAsig = Boolean(actual);
            const notifTg = actual ? Boolean(actual.notificar_tg) : true;
            const notifMail = actual ? Boolean(actual.notificar_correo) : true;

            return `
                <tr class="hover:bg-gray-800/40">
                    <td class="p-2.5 text-center">
                        <input type="checkbox" class="asig-chk w-4 h-4 accent-cyan-500 cursor-pointer" data-cat-id="${cat.id}" ${isAsig ? 'checked' : ''}>
                    </td>
                    <td class="p-2.5 text-[10px] font-mono text-gray-400">${escHtml(cat.tipo_opcion || 'SOPORTE')}</td>
                    <td class="p-2.5 font-semibold text-white">${escHtml(cat.nombre)}</td>
                    <td class="p-2.5 text-center">
                        <input type="checkbox" class="asig-tg w-4 h-4 accent-sky-500 cursor-pointer" data-cat-id="${cat.id}" ${notifTg ? 'checked' : ''}>
                    </td>
                    <td class="p-2.5 text-center">
                        <input type="checkbox" class="asig-mail w-4 h-4 accent-amber-500 cursor-pointer" data-cat-id="${cat.id}" ${notifMail ? 'checked' : ''}>
                    </td>
                </tr>`;
        }).join('');
    }

    document.getElementById('modal-asignar').classList.remove('hidden');
}

function cerrarModalAsignar() {
    document.getElementById('modal-asignar').classList.add('hidden');
}

async function guardarAsignaciones(e) {
    e.preventDefault();

    const userId = document.getElementById('asig-user-id').value.trim();
    const checks = Array.from(document.querySelectorAll('.asig-chk:checked'));

    const asignaciones = checks.map(chk => {
        const catId = parseInt(chk.dataset.catId, 10);
        const tgEl = document.querySelector(`.asig-tg[data-cat-id="${catId}"]`);
        const mailEl = document.querySelector(`.asig-mail[data-cat-id="${catId}"]`);
        return {
            categoria_id: catId,
            notificar_tg: tgEl ? tgEl.checked : true,
            notificar_correo: mailEl ? mailEl.checked : true
        };
    });

    const res = await fetch(`/api/admin/usuarios/${encodeURIComponent(userId)}/asignaciones`, {
        method: 'PUT',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ asignaciones })
    });
    const data = await res.json();

    if (data.status === 'ok') {
        cerrarModalAsignar();
        Swal.fire({ ...swalUsrDark, icon: 'success', title: 'Asignado', text: data.message, timer: 1200, showConfirmButton: false });
        cargarUsuarios();
    } else {
        Swal.fire({ ...swalUsrDark, icon: 'error', title: 'Error', text: data.message || 'No se pudieron guardar las asignaciones' });
    }
}

function escHtml(str) {
    return String(str ?? '')
        .replace(/&/g, '&amp;')
        .replace(/</g, '&lt;')
        .replace(/>/g, '&gt;')
        .replace(/"/g, '&quot;');
}

function escAttr(str) {
    return String(str ?? '').replace(/'/g, "\\'");
}