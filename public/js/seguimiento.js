let segTickets = [];
let ticketSeleccionadoId = null;

let sugerenciasEquipos = [];
let indiceSugerenciaActiva = -1;
let timerBusquedaEquipo = null;

const swalSegDark = {
    background: '#111827',
    color: '#f9fafb'
};

document.addEventListener('DOMContentLoaded', async () => {
    inicializarBuscadorEquipos();
    const params = new URLSearchParams(window.location.search);
    const inicialId = parseInt(params.get('ticket') || '0', 10);
    await cargarTicketsSeguimiento(inicialId > 0 ? inicialId : null);
});

async function cargarTicketsSeguimiento(seleccionarId = null) {
    const cont = document.getElementById('lista-tickets-seguimiento');
    try {
        const res = await fetch('/api/soporte/tickets?estado=TODOS');
        const data = await res.json();
        if (!res.ok || data.status !== 'ok') {
            throw new Error(data.message || `HTTP ${res.status} al cargar tickets`);
        }
        segTickets = Array.isArray(data.tickets) ? data.tickets : [];
        renderListaSeguimiento();

        const targetId = seleccionarId || ticketSeleccionadoId || (segTickets[0]?.id ?? null);
        if (targetId) {
            await seleccionarTicket(targetId);
        }
    } catch (e) {
        console.error('Error cargando tickets para seguimiento:', e);
        if (cont) {
            cont.innerHTML = `<div class="p-6 text-center text-xs text-red-400"><i class="fas fa-exclamation-triangle mr-1"></i>${escHtml(e.message || 'Error al cargar tickets')}</div>`;
        }
    }
}

function renderListaSeguimiento() {
    const cont = document.getElementById('lista-tickets-seguimiento');
    if (!cont) return;

    const q = (document.getElementById('buscar-seg-ticket')?.value || '').trim().toLowerCase();
    const lista = segTickets.filter(t => {
        if (!q) return true;
        return `${t.codigo_ticket || ''} ${t.area_servicio || ''} ${t.categoria_nombre || ''} ${t.asunto || ''} ${t.equipo_referencia || ''}`.toLowerCase().includes(q);
    });

    if (lista.length === 0) {
        cont.innerHTML = `<div class="p-6 text-center text-xs text-gray-500">Sin tickets encontrados.</div>`;
        return;
    }

    cont.innerHTML = lista.map(t => {
        const activo = Number(t.id) === Number(ticketSeleccionadoId);
        return `
            <button type="button" onclick="seleccionarTicket(${t.id})" class="w-full text-left p-3.5 transition cursor-pointer ${activo ? 'bg-cyan-500/15 border-l-2 border-cyan-400' : 'hover:bg-gray-800/50'}">
                <div class="flex justify-between items-center gap-2">
                    <span class="font-mono font-bold text-xs text-cyan-300">${escHtml(t.codigo_ticket)}</span>
                    <span class="text-[10px] font-bold px-2 py-0.5 rounded bg-gray-800 text-gray-300">${escHtml(t.estado)}</span>
                </div>
                <div class="text-xs font-semibold text-white truncate mt-1">${escHtml(t.asunto)}</div>
                <div class="text-[11px] text-gray-400 truncate">${escHtml(t.categoria_nombre)} · ${escHtml(t.area_servicio)}</div>
            </button>`;
    }).join('');
}

async function seleccionarTicket(id) {
    ticketSeleccionadoId = Number(id);
    renderListaSeguimiento();

    const t = segTickets.find(item => Number(item.id) === Number(ticketSeleccionadoId));
    if (!t) return;

    document.getElementById('panel-vacio-seg').classList.add('hidden');
    document.getElementById('panel-detalle-seg').classList.remove('hidden');

    document.getElementById('seg-codigo').textContent = t.codigo_ticket;
    document.getElementById('seg-estado-badge').innerHTML = `<span class="px-2 py-0.5 rounded text-[10px] font-bold bg-cyan-500/20 text-cyan-300 border border-cyan-500/40">${escHtml(t.estado)}</span>`;
    document.getElementById('seg-asunto').textContent = t.asunto;
    document.getElementById('seg-meta').textContent = `Sistema/Opción: ${t.categoria_nombre} | Área: ${t.area_servicio} | Solicitante: ${t.solicitante_nombre || '--'} (DNI: ${t.solicitante_dni}) | Prioridad: ${t.prioridad}`;
    document.getElementById('seg-creado').textContent = t.created_at || '--';
    document.getElementById('seg-responsable').textContent = t.asignado_nombre || 'Sin asignar';
    document.getElementById('seg-descripcion').textContent = t.descripcion || '';

    const rdEl = document.getElementById('seg-rustdesk');
    rdEl.textContent = t.rustdesk_id
        ? `RustDesk ID: ${t.rustdesk_id}${t.rustdesk_pass_temp ? ` | Clave Temp: ${t.rustdesk_pass_temp}` : ''}`
        : '';

    document.getElementById('seg-nuevo-estado').value = t.estado || 'PENDIENTE';
    document.getElementById('seg-solucion').value = t.solucion_detalle || '';
    document.getElementById('seg-comentario').value = '';

    const eqRefEl = document.getElementById('seg-equipo-ref');
    const eqEstEl = document.getElementById('seg-estado-equipo');
    const eqRecEl = document.getElementById('seg-recomendacion');
    if (eqRefEl) eqRefEl.value = t.equipo_referencia || '';
    if (eqEstEl) eqEstEl.value = t.estado_equipo || '';
    if (eqRecEl) eqRecEl.value = t.recomendacion_soporte || '';
    cerrarDropdownEquipos();

    await cargarHistorial(ticketSeleccionadoId);
}

async function cargarHistorial(ticketId) {
    const cont = document.getElementById('seg-historial-lista');
    if (!cont) return;

    try {
        const res = await fetch(`/api/soporte/tickets/${encodeURIComponent(ticketId)}/historial`);
        const data = await res.json();
        const items = (res.ok && data.status === 'ok' && Array.isArray(data.historial)) ? data.historial : [];

        if (items.length === 0) {
            cont.innerHTML = `<div class="text-xs text-gray-500">Sin movimientos registrados aún.</div>`;
            return;
        }

        cont.innerHTML = items.map(h => `
            <div class="bg-gray-900 border border-gray-800 rounded-lg p-3">
                <div class="flex justify-between items-center text-[11px]">
                    <span class="font-bold text-amber-300">${escHtml(h.accion)} <span class="text-gray-400 font-normal">por ${escHtml(h.actor_etiqueta)}</span></span>
                    <span class="font-mono text-gray-500">${escHtml(h.created_at)}</span>
                </div>
                <p class="text-xs text-gray-300 mt-1">${escHtml(h.comentario || '')}</p>
            </div>`).join('');
    } catch (e) {
        cont.innerHTML = `<div class="text-xs text-red-400">Error al cargar historial.</div>`;
    }
}

async function guardarActualizacionTicket(e) {
    e.preventDefault();
    if (!ticketSeleccionadoId) return;

    const payload = {
        estado: document.getElementById('seg-nuevo-estado').value,
        solucion_detalle: document.getElementById('seg-solucion').value.trim(),
        comentario: document.getElementById('seg-comentario').value.trim()
    };

    const res = await fetch(`/api/soporte/tickets/${encodeURIComponent(ticketSeleccionadoId)}/estado`, {
        method: 'PUT',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(payload)
    });
    const data = await res.json();

    if (data.status === 'ok') {
        Swal.fire({ ...swalSegDark, icon: 'success', title: 'Actualizado', text: data.message, timer: 1200, showConfirmButton: false });
        await cargarTicketsSeguimiento(ticketSeleccionadoId);
    } else {
        Swal.fire({ ...swalSegDark, icon: 'error', title: 'Error', text: data.message || 'No se pudo actualizar' });
    }
}

function inicializarBuscadorEquipos() {
    const input = document.getElementById('seg-equipo-ref');
    const dropdown = document.getElementById('dropdown-equipos-sugeridos');
    if (!input || !dropdown) return;

    input.addEventListener('input', () => {
        clearTimeout(timerBusquedaEquipo);
        const q = input.value.trim();

        if (q.length < 3) {
            sugerenciasEquipos = [];
            indiceSugerenciaActiva = -1;
            cerrarDropdownEquipos();
            return;
        }

        timerBusquedaEquipo = setTimeout(() => {
            buscarEquiposApi(q);
        }, 180);
    });

    input.addEventListener('focus', () => {
        const q = input.value.trim();
        if (q.length >= 3 && sugerenciasEquipos.length > 0) {
            dropdown.classList.remove('hidden');
        }
    });

    input.addEventListener('keydown', (e) => {
        const visible = !dropdown.classList.contains('hidden') && sugerenciasEquipos.length > 0;

        if (e.key === 'ArrowDown') {
            e.preventDefault();
            if (!visible) return;
            indiceSugerenciaActiva = (indiceSugerenciaActiva + 1) % sugerenciasEquipos.length;
            renderDropdownEquipos();
        } else if (e.key === 'ArrowUp') {
            e.preventDefault();
            if (!visible) return;
            indiceSugerenciaActiva = (indiceSugerenciaActiva - 1 + sugerenciasEquipos.length) % sugerenciasEquipos.length;
            renderDropdownEquipos();
        } else if (e.key === 'Enter') {
            if (visible && indiceSugerenciaActiva >= 0 && sugerenciasEquipos[indiceSugerenciaActiva]) {
                e.preventDefault();
                elegirSugerenciaEquipo(indiceSugerenciaActiva);
            }
        } else if (e.key === 'Escape') {
            cerrarDropdownEquipos();
        }
    });

    input.addEventListener('blur', () => {
        setTimeout(() => cerrarDropdownEquipos(), 150);
    });
}

async function buscarEquiposApi(q = '') {
    const dropdown = document.getElementById('dropdown-equipos-sugeridos');
    if (!dropdown) return;

    if (q.trim().length < 3) {
        cerrarDropdownEquipos();
        return;
    }

    try {
        const res = await fetch(`/api/soporte/equipos-autocompletar?q=${encodeURIComponent(q.trim())}`);
        const data = await res.json();
        if (res.ok && data.status === 'ok') {
            sugerenciasEquipos = Array.isArray(data.equipos) ? data.equipos : [];
            indiceSugerenciaActiva = sugerenciasEquipos.length > 0 ? 0 : -1;
            renderDropdownEquipos();
        }
    } catch (e) {
        console.error('Error buscando equipos:', e);
    }
}

function renderDropdownEquipos() {
    const input = document.getElementById('seg-equipo-ref');
    const dropdown = document.getElementById('dropdown-equipos-sugeridos');
    if (!input || !dropdown) return;

    if (sugerenciasEquipos.length === 0) {
        dropdown.innerHTML = `<div class="px-3.5 py-2.5 text-[11px] text-gray-400">Sin coincidencias en PCs registradas. Puedes escribir libremente (ej. impresora).</div>`;
        dropdown.classList.remove('hidden');
        return;
    }

    dropdown.innerHTML = sugerenciasEquipos.map((eq, idx) => {
        const activa = idx === indiceSugerenciaActiva;
        return `
            <button type="button"
                onmousedown="event.preventDefault(); elegirSugerenciaEquipo(${idx})"
                class="w-full text-left px-3.5 py-2.5 transition cursor-pointer flex flex-col ${activa ? 'bg-gray-800 text-white border-l-2 border-cyan-400' : 'hover:bg-gray-800/80 text-gray-200'}">
                <span class="text-xs font-semibold ${activa ? 'text-cyan-300' : 'text-white'}">${escHtml(eq.hostname)}</span>
                <span class="text-[11px] font-mono text-amber-300 mt-0.5">ID: ${escHtml(eq.id)}${eq.ip_address ? ` · IP: ${escHtml(eq.ip_address)}` : ''}</span>
            </button>`;
    }).join('');

    dropdown.classList.remove('hidden');
    const itemActivo = dropdown.children[indiceSugerenciaActiva];
    if (itemActivo) {
        itemActivo.scrollIntoView({ block: 'nearest' });
    }
}

function elegirSugerenciaEquipo(idx) {
    const eq = sugerenciasEquipos[idx];
    const input = document.getElementById('seg-equipo-ref');
    if (!eq || !input) return;

    input.value = `${eq.hostname} [ID: ${eq.id}]`;
    cerrarDropdownEquipos();
}

function cerrarDropdownEquipos() {
    const dropdown = document.getElementById('dropdown-equipos-sugeridos');
    if (dropdown) dropdown.classList.add('hidden');
}

function elegirSugerenciaEquipo(idx) {
    const eq = sugerenciasEquipos[idx];
    const input = document.getElementById('seg-equipo-ref');
    if (!eq || !input) return;

    input.value = `${eq.hostname} [ID: ${eq.id}]`;
    cerrarDropdownEquipos();
}


function escHtml(str) {
    return String(str ?? '')
        .replace(/&/g, '&amp;')
        .replace(/</g, '&lt;')
        .replace(/>/g, '&gt;')
        .replace(/"/g, '&quot;');
}
