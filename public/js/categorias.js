let categoriasCache = [];

const swalDark = {
    background: '#111827',
    color: '#f9fafb'
};

document.addEventListener('DOMContentLoaded', () => {
    cargarCategorias();
});

async function cargarCategorias() {
    const tbody = document.getElementById('tabla-categorias-body');
    if (!tbody) return;

    try {
        const res = await fetch('/api/admin/categorias');
        const data = await res.json();

        if (!res.ok || data.status !== 'ok') {
            throw new Error(data.message || 'No se pudo cargar el catálogo');
        }

        categoriasCache = Array.isArray(data.categorias) ? data.categorias : [];
        renderizarCategorias();
    } catch (err) {
        tbody.innerHTML = `
            <tr>
                <td colspan="6" class="p-8 text-center text-red-400">
                    <i class="fas fa-exclamation-triangle mr-2"></i>${escaparHtml(err.message)}
                </td>
            </tr>`;
    }
}

function badgeTipoOpcion(tipo) {
    const t = (tipo || 'SOPORTE').toUpperCase();
    if (t === 'SISTEMA') {
        return `<span class="px-2 py-0.5 rounded text-[10px] font-bold bg-indigo-500/20 text-indigo-300 border border-indigo-500/40">SISTEMA</span>`;
    }
    if (t === 'INSTALACION_SISTEMA') {
        return `<span class="px-2 py-0.5 rounded text-[10px] font-bold bg-amber-500/20 text-amber-300 border border-amber-500/40">INST. SISTEMA</span>`;
    }
    return `<span class="px-2 py-0.5 rounded text-[10px] font-bold bg-cyan-500/20 text-cyan-300 border border-cyan-500/40">SOPORTE</span>`;
}

function badgePrioridad(prio) {
    const p = (prio || 'MEDIA').toUpperCase();
    if (p === 'ALTA') {
        return `<span class="px-2 py-0.5 rounded text-[10px] font-bold bg-red-500/20 text-red-300 border border-red-500/40">ALTA</span>`;
    }
    if (p === 'BAJA') {
        return `<span class="px-2 py-0.5 rounded text-[10px] font-bold bg-gray-700 text-gray-300 border border-gray-600">BAJA</span>`;
    }
    return `<span class="px-2 py-0.5 rounded text-[10px] font-bold bg-yellow-500/20 text-yellow-300 border border-yellow-500/40">MEDIA</span>`;
}

function renderizarCategorias() {
    const tbody = document.getElementById('tabla-categorias-body');
    const badgeTotal = document.getElementById('badge-total-cat');
    if (!tbody) return;

    const filtroTipo = (document.getElementById('filtro-tipo-cat')?.value || 'TODOS').toUpperCase();
    const query = (document.getElementById('buscar-cat')?.value || '').trim().toLowerCase();

    const filtradas = categoriasCache.filter(item => {
        const tipoItem = (item.tipo_opcion || 'SOPORTE').toUpperCase();
        const pasaTipo = (filtroTipo === 'TODOS' || tipoItem === filtroTipo);
        const texto = `${item.tipo_opcion || ''} ${item.nombre || ''} ${item.descripcion || ''}`.toLowerCase();
        const pasaTexto = (!query || texto.includes(query));
        return pasaTipo && pasaTexto;
    });

    if (badgeTotal) {
        badgeTotal.textContent = `Total: ${filtradas.length}`;
    }

    if (filtradas.length === 0) {
        tbody.innerHTML = `
            <tr>
                <td colspan="6" class="p-8 text-center text-gray-500">
                    No hay opciones registradas con ese filtro.
                </td>
            </tr>`;
        return;
    }

    tbody.innerHTML = filtradas.map(item => {
        const estadoBadge = item.activo
            ? `<span class="px-2 py-0.5 rounded-full text-[10px] font-bold bg-green-500/20 text-green-300 border border-green-500/40">Activo</span>`
            : `<span class="px-2 py-0.5 rounded-full text-[10px] font-bold bg-red-500/20 text-red-300 border border-red-500/40">Inactivo</span>`;

        const itemJson = encodeURIComponent(JSON.stringify(item));

        return `
            <tr class="hover:bg-gray-800/50 transition">
                <td class="p-3 whitespace-nowrap">${badgeTipoOpcion(item.tipo_opcion)}</td>
                <td class="p-3 font-semibold text-white">${escaparHtml(item.nombre)}</td>
                <td class="p-3 text-gray-400">${escaparHtml(item.descripcion || '--')}</td>
                <td class="p-3 text-center whitespace-nowrap">${badgePrioridad(item.prioridad_defecto)}</td>
                <td class="p-3 text-center whitespace-nowrap">${estadoBadge}</td>
                <td class="p-3 text-right whitespace-nowrap space-x-1.5">
                    <button onclick="editarCategoriaDesdeBtn('${itemJson}')" title="Editar" class="px-2.5 py-1.5 bg-yellow-600 hover:bg-yellow-500 text-white rounded text-xs transition cursor-pointer">
                        <i class="fas fa-edit"></i>
                    </button>
                    <button onclick="eliminarCategoria(${item.id}, '${escaparAtributo(item.nombre)}')" title="Eliminar" class="px-2.5 py-1.5 bg-red-600 hover:bg-red-500 text-white rounded text-xs transition cursor-pointer">
                        <i class="fas fa-trash-alt"></i>
                    </button>
                </td>
            </tr>`;
    }).join('');
}

function abrirModalCategoria(item = null) {
    document.getElementById('form-categoria').reset();
    document.getElementById('cat-id').value = item ? item.id : '';
    document.getElementById('cat-tipo').value = item?.tipo_opcion || 'SOPORTE';
    document.getElementById('cat-nombre').value = item?.nombre || '';
    document.getElementById('cat-descripcion').value = item?.descripcion || '';
    document.getElementById('cat-prioridad').value = item?.prioridad_defecto || 'MEDIA';
    document.getElementById('cat-activo').checked = item ? Boolean(item.activo) : true;

    document.getElementById('titulo-modal-cat').innerHTML = item
        ? `<i class="fas fa-edit text-yellow-400 mr-2"></i>Editar Opción de Soporte`
        : `<i class="fas fa-tag text-purple-400 mr-2"></i>Nueva Opción de Soporte`;

    document.getElementById('modal-categoria').classList.remove('hidden');
    setTimeout(() => document.getElementById('cat-nombre')?.focus(), 80);
}

function editarCategoriaDesdeBtn(encoded) {
    try {
        const item = JSON.parse(decodeURIComponent(encoded));
        abrirModalCategoria(item);
    } catch (e) {
        console.error(e);
    }
}

function cerrarModalCategoria() {
    document.getElementById('modal-categoria').classList.add('hidden');
}

async function guardarCategoria(e) {
    e.preventDefault();

    const id = document.getElementById('cat-id').value.trim();
    const payload = {
        tipo_opcion: document.getElementById('cat-tipo').value,
        nombre: document.getElementById('cat-nombre').value.trim(),
        descripcion: document.getElementById('cat-descripcion').value.trim(),
        prioridad_defecto: document.getElementById('cat-prioridad').value,
        activo: document.getElementById('cat-activo').checked
    };

    const url = id ? `/api/admin/categorias/${encodeURIComponent(id)}` : '/api/admin/categorias';
    const method = id ? 'PUT' : 'POST';

    const res = await fetch(url, {
        method,
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(payload)
    });
    const data = await res.json();

    if (data.status === 'ok') {
        cerrarModalCategoria();
        Swal.fire({ ...swalDark, icon: 'success', title: 'Guardado', text: data.message, timer: 1200, showConfirmButton: false });
        cargarCategorias();
    } else {
        Swal.fire({ ...swalDark, icon: 'error', title: 'Atención', text: data.message || 'No se pudo guardar' });
    }
}

function eliminarCategoria(id, nombre) {
    Swal.fire({
        ...swalDark,
        title: '¿Eliminar opción?',
        text: `Se eliminará "${nombre}" del catálogo.`,
        icon: 'warning',
        showCancelButton: true,
        confirmButtonColor: '#dc2626',
        cancelButtonColor: '#374151',
        confirmButtonText: 'Sí, eliminar',
        cancelButtonText: 'Cancelar'
    }).then(async (result) => {
        if (!result.isConfirmed) return;

        const res = await fetch(`/api/admin/categorias/${encodeURIComponent(id)}`, { method: 'DELETE' });
        const data = await res.json();

        if (data.status === 'ok') {
            Swal.fire({ ...swalDark, icon: 'success', title: 'Eliminado', text: data.message, timer: 1100, showConfirmButton: false });
            cargarCategorias();
        } else {
            Swal.fire({ ...swalDark, icon: 'error', title: 'Error', text: data.message || 'No se pudo eliminar' });
        }
    });
}

function escaparHtml(str) {
    return String(str ?? '')
        .replace(/&/g, '&amp;')
        .replace(/</g, '&lt;')
        .replace(/>/g, '&gt;')
        .replace(/"/g, '&quot;');
}

function escaparAtributo(str) {
    return String(str ?? '').replace(/'/g, "\\'");
}