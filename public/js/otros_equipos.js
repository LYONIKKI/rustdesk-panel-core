let otrosEquiposCache = [];

const swalOeDark = {
    background: '#111827',
    color: '#f9fafb'
};

document.addEventListener('DOMContentLoaded', cargarOtrosEquipos);

async function cargarOtrosEquipos() {
    const tbody = document.getElementById('tabla-otros-equipos-body');
    try {
        const res = await fetch('/api/otros-equipos');
        const data = await res.json();
        if (!res.ok || data.status !== 'ok') {
            throw new Error(data.message || 'No se pudieron cargar los equipos');
        }
        otrosEquiposCache = Array.isArray(data.equipos) ? data.equipos : [];
        renderizarOtrosEquipos();
    } catch (err) {
        if (tbody) {
            tbody.innerHTML = `<tr><td colspan="8" class="p-8 text-center text-red-400">${escHtml(err.message)}</td></tr>`;
        }
    }
}

function renderizarOtrosEquipos() {
    const tbody = document.getElementById('tabla-otros-equipos-body');
    const badge = document.getElementById('badge-total-otros');
    if (!tbody) return;

    const q = (document.getElementById('buscar-otro-equipo')?.value || '').trim().toLowerCase();
    const filtrados = otrosEquiposCache.filter(it => {
        if (!q) return true;
        return `${it.tipo_equipo} ${it.nombre_equipo} ${it.area_servicio} ${it.marca_modelo} ${it.serie_codigo} ${it.ip_address} ${it.estado}`.toLowerCase().includes(q);
    });

    if (badge) badge.textContent = `Total: ${filtrados.length}`;

    if (filtrados.length === 0) {
        tbody.innerHTML = `<tr><td colspan="8" class="p-8 text-center text-gray-500">Sin equipos registrados.</td></tr>`;
        return;
    }

    tbody.innerHTML = filtrados.map(it => `
        <tr class="hover:bg-gray-800/50 transition">
            <td class="p-3 font-mono font-bold text-amber-300">${escHtml(it.tipo_equipo)}</td>
            <td class="p-3">
                <div class="font-semibold text-white">${escHtml(it.nombre_equipo)}</div>
                <div class="text-[11px] text-gray-400">${escHtml(it.area_servicio || '--')}</div>
            </td>
            <td class="p-3 text-gray-300">${escHtml(it.marca_modelo || '--')}</td>
            <td class="p-3 font-mono text-cyan-300">${escHtml(it.serie_codigo || '--')}</td>
            <td class="p-3 font-mono text-gray-300">${escHtml(it.ip_address || '--')}</td>
            <td class="p-3 text-center">
                <span class="px-2 py-0.5 rounded-full text-[10px] font-bold bg-gray-800 text-gray-200 border border-gray-700">${escHtml(it.estado)}</span>
            </td>
            <td class="p-3 font-mono text-[11px] text-gray-400">${escHtml(it.updated_at || '--')}</td>
            <td class="p-3 text-right whitespace-nowrap space-x-1">
                <button onclick="editarOtroEquipo(${it.id})" class="px-2.5 py-1 bg-amber-600 hover:bg-amber-500 text-white rounded text-xs cursor-pointer" title="Editar">
                    <i class="fas fa-edit"></i>
                </button>
                <button onclick="eliminarOtroEquipo(${it.id})" class="px-2.5 py-1 bg-red-700 hover:bg-red-600 text-white rounded text-xs cursor-pointer" title="Eliminar">
                    <i class="fas fa-trash"></i>
                </button>
            </td>
        </tr>
    `).join('');
}

function abrirModalOtroEquipo() {
    document.getElementById('form-otro-equipo').reset();
    document.getElementById('oe-id').value = '';
    document.getElementById('titulo-modal-otro').textContent = 'Registrar Otro Equipo';
    document.getElementById('modal-otro-equipo').classList.remove('hidden');
}

function cerrarModalOtroEquipo() {
    document.getElementById('modal-otro-equipo').classList.add('hidden');
}

function editarOtroEquipo(id) {
    const it = otrosEquiposCache.find(x => Number(x.id) === Number(id));
    if (!it) return;

    document.getElementById('oe-id').value = it.id;
    document.getElementById('oe-tipo').value = it.tipo_equipo || 'IMPRESORA';
    document.getElementById('oe-estado').value = it.estado || 'OPERATIVO';
    document.getElementById('oe-nombre').value = it.nombre_equipo || '';
    document.getElementById('oe-area').value = it.area_servicio || '';
    document.getElementById('oe-marca').value = it.marca_modelo || '';
    document.getElementById('oe-serie').value = it.serie_codigo || '';
    document.getElementById('oe-ip').value = it.ip_address || '';
    document.getElementById('oe-obs').value = it.observacion || '';

    document.getElementById('titulo-modal-otro').textContent = 'Editar Otro Equipo';
    document.getElementById('modal-otro-equipo').classList.remove('hidden');
}

async function guardarOtroEquipo(e) {
    e.preventDefault();
    const id = document.getElementById('oe-id').value;
    const payload = {
        tipo_equipo: document.getElementById('oe-tipo').value,
        estado: document.getElementById('oe-estado').value,
        nombre_equipo: document.getElementById('oe-nombre').value.trim(),
        area_servicio: document.getElementById('oe-area').value.trim(),
        marca_modelo: document.getElementById('oe-marca').value.trim(),
        serie_codigo: document.getElementById('oe-serie').value.trim(),
        ip_address: document.getElementById('oe-ip').value.trim(),
        observacion: document.getElementById('oe-obs').value.trim()
    };

    const url = id ? `/api/otros-equipos/${encodeURIComponent(id)}` : '/api/otros-equipos';
    const method = id ? 'PUT' : 'POST';

    const res = await fetch(url, {
        method,
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(payload)
    });
    const data = await res.json();

    if (data.status === 'ok') {
        cerrarModalOtroEquipo();
        Swal.fire({ ...swalOeDark, icon: 'success', title: 'Listo', text: data.message, timer: 1200, showConfirmButton: false });
        cargarOtrosEquipos();
    } else {
        Swal.fire({ ...swalOeDark, icon: 'error', title: 'Error', text: data.message || 'No se pudo guardar' });
    }
}

async function eliminarOtroEquipo(id) {
    const confirm = await Swal.fire({
        ...swalOeDark,
        icon: 'warning',
        title: '¿Eliminar equipo?',
        text: 'Esta acción no se puede deshacer.',
        showCancelButton: true,
        confirmButtonText: 'Sí, eliminar',
        cancelButtonText: 'Cancelar'
    });
    if (!confirm.isConfirmed) return;

    const res = await fetch(`/api/otros-equipos/${encodeURIComponent(id)}`, { method: 'DELETE' });
    const data = await res.json();

    if (data.status === 'ok') {
        Swal.fire({ ...swalOeDark, icon: 'success', title: 'Eliminado', text: data.message, timer: 1100, showConfirmButton: false });
        cargarOtrosEquipos();
    } else {
        Swal.fire({ ...swalOeDark, icon: 'error', title: 'Error', text: data.message || 'No se pudo eliminar' });
    }
}

function escHtml(str) {
    return String(str ?? '')
        .replace(/&/g, '&amp;')
        .replace(/</g, '&lt;')
        .replace(/>/g, '&gt;')
        .replace(/"/g, '&quot;');
}