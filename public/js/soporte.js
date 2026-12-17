let ticketsCache = [];
let categoriasSoporteCache = [];

const swalTktDark = {
    background: '#111827',
    color: '#f9fafb'
};

document.addEventListener('DOMContentLoaded', async () => {
    await Promise.all([cargarCategoriasSoporte(), cargarTickets()]);
});

async function cargarCategoriasSoporte() {
    try {
        const res = await fetch('/api/soporte/categorias');
        const data = await res.json();
        if (res.ok && data.status === 'ok') {
            categoriasSoporteCache = Array.isArray(data.categorias) ? data.categorias : [];
            const sel = document.getElementById('tkt-categoria');
            if (sel) {
                sel.innerHTML = `<option value="">Seleccione sistema u opción...</option>` +
                    categoriasSoporteCache
                        .filter(c => c.activo !== false)
                        .map(c => `<option value="${c.id}" data-prio="${escAttr(c.prioridad_defecto || 'MEDIA')}">${escHtml(c.nombre)} (${escHtml(c.tipo_opcion || 'SOPORTE')})</option>`)
                        .join('');
            }
        }
    } catch (e) {
        console.error('Error cargando categorías de soporte:', e);
    }
}

function aplicarPrioridadDefecto() {
    const sel = document.getElementById('tkt-categoria');
    const prioSel = document.getElementById('tkt-prioridad');
    if (!sel || !prioSel) return;
    const opt = sel.options[sel.selectedIndex];
    const prio = opt?.dataset?.prio;
    if (prio) {
        prioSel.value = prio.toUpperCase();
    }
}

async function cargarTickets() {
    const tbody = document.getElementById('tabla-tickets-body');
    if (!tbody) return;

    const estado = document.getElementById('filtro-estado-ticket')?.value || 'TODOS';

    try {
        const res = await fetch(`/api/soporte/tickets?estado=${encodeURIComponent(estado)}`);
        const data = await res.json();
        if (!res.ok || data.status !== 'ok') {
            throw new Error(data.message || 'No se pudieron cargar los tickets');
        }
        ticketsCache = Array.isArray(data.tickets) ? data.tickets : [];
        renderizarTickets();
    } catch (err) {
        tbody.innerHTML = `
            <tr>
                <td colspan="8" class="p-8 text-center text-red-400">
                    <i class="fas fa-exclamation-triangle mr-2"></i>${escHtml(err.message)}
                </td>
            </tr>`;
    }
}

function badgeEstadoTkt(estado) {
    const e = (estado || 'PENDIENTE').toUpperCase();
    if (e === 'RESUELTO' || e === 'CERRADO') {
        return `<span class="px-2 py-0.5 rounded-full text-[10px] font-bold bg-green-500/20 text-green-300 border border-green-500/40">${escHtml(e)}</span>`;
    }
    if (e === 'EN_ATENCION') {
        return `<span class="px-2 py-0.5 rounded-full text-[10px] font-bold bg-amber-500/20 text-amber-300 border border-amber-500/40">EN ATENCIÓN</span>`;
    }
    return `<span class="px-2 py-0.5 rounded-full text-[10px] font-bold bg-red-500/20 text-red-300 border border-red-500/40">PENDIENTE</span>`;
}

function badgePrioridadTkt(prio) {
    const p = (prio || 'MEDIA').toUpperCase();
    if (p === 'ALTA') {
        return `<span class="px-2 py-0.5 rounded text-[10px] font-bold bg-red-500/20 text-red-300 border border-red-500/40">ALTA</span>`;
    }
    if (p === 'BAJA') {
        return `<span class="px-2 py-0.5 rounded text-[10px] font-bold bg-gray-700 text-gray-300 border border-gray-600">BAJA</span>`;
    }
    return `<span class="px-2 py-0.5 rounded text-[10px] font-bold bg-yellow-500/20 text-yellow-300 border border-yellow-500/40">MEDIA</span>`;
}

function renderizarTickets() {
    const tbody = document.getElementById('tabla-tickets-body');
    const badgeTotal = document.getElementById('badge-total-tickets');
    if (!tbody) return;

    const query = (document.getElementById('buscar-ticket')?.value || '').trim().toLowerCase();

    const filtrados = ticketsCache.filter(t => {
        if (!query) return true;
        const texto = `${t.codigo_ticket || ''} ${t.solicitante_dni || ''} ${t.solicitante_nombre || ''} ${t.solicitante_wsp || ''} ${t.area_servicio || ''} ${t.categoria_nombre || ''} ${t.asunto || ''} ${t.rustdesk_id || ''} ${t.asignado_nombre || ''}`.toLowerCase();
        return texto.includes(query);
    });

    if (badgeTotal) {
        badgeTotal.textContent = `Total: ${filtrados.length}`;
    }

    if (filtrados.length === 0) {
        tbody.innerHTML = `
            <tr>
                <td colspan="8" class="p-8 text-center text-gray-500">
                    No hay tickets registrados con ese filtro.
                </td>
            </tr>`;
        return;
    }

    tbody.innerHTML = filtrados.map(t => {
        const rustdeskHtml = t.rustdesk_id
            ? `<div class="text-[11px] text-cyan-300 font-mono mt-0.5"><i class="fas fa-desktop mr-1"></i>RD: ${escHtml(t.rustdesk_id)}${t.rustdesk_pass_temp ? ` / ${escHtml(t.rustdesk_pass_temp)}` : ''}</div>`
            : '';

        const wspLimpio = (t.solicitante_wsp || '').replace(/\D/g, '');
        const mensajeWsp = `Hola ${t.solicitante_nombre || 'usuario'}, te escribimos de Soporte Técnico UEI respecto a tu ticket ${t.codigo_ticket} (${t.categoria_nombre}). Tu soporte ha quedado listo/atendido.`;
        const wspHtml = wspLimpio
            ? `<div class="mt-1"><a href="https://wa.me/51${wspLimpio}?text=${encodeURIComponent(mensajeWsp)}" target="_blank" rel="noopener noreferrer" title="Contactar por WhatsApp" class="inline-flex items-center gap-1 px-2 py-0.5 rounded bg-green-600/20 text-green-300 border border-green-500/40 hover:bg-green-600/30 text-[10px] font-mono font-semibold transition"><i class="fab fa-whatsapp"></i>${escHtml(t.solicitante_wsp)}</a></div>`
            : '';

        return `
            <tr class="hover:bg-gray-800/50 transition">
                <td class="p-3 whitespace-nowrap">
                    <div class="font-mono font-bold text-cyan-300">${escHtml(t.codigo_ticket)}</div>
                    <div class="text-[11px] text-gray-400 font-mono">${escHtml(t.created_at || '')}</div>
                </td>
                <td class="p-3">
                    <div class="font-semibold text-white">${escHtml(t.solicitante_nombre || 'Sin nombre')}</div>
                    <div class="text-[11px] text-gray-400 font-mono">DNI: ${escHtml(t.solicitante_dni)} · ${escHtml(t.area_servicio)}</div>
                    ${wspHtml}
                </td>
                <td class="p-3 font-semibold text-purple-300">${escHtml(t.categoria_nombre)}</td>
                <td class="p-3 max-w-xs">
                    <div class="font-semibold text-white truncate">${escHtml(t.asunto)}</div>
                    <div class="text-[11px] text-gray-400 truncate">${escHtml(t.descripcion)}</div>
                    ${rustdeskHtml}
                </td>
                <td class="p-3 text-center whitespace-nowrap">${badgePrioridadTkt(t.prioridad)}</td>
                <td class="p-3 text-center whitespace-nowrap">${badgeEstadoTkt(t.estado)}</td>
                <td class="p-3 text-gray-300">${escHtml(t.asignado_nombre || 'Sin asignar')}</td>
                <td class="p-3 text-right whitespace-nowrap">
                    <a href="/soporte/seguimiento?ticket=${t.id}" title="Ver seguimiento y atender" class="inline-flex items-center gap-1 px-2.5 py-1.5 bg-indigo-600 hover:bg-indigo-500 text-white rounded text-xs font-semibold transition">
                        <i class="fas fa-stream"></i>
                        <span>Seguimiento</span>
                    </a>
                </td>
            </tr>`;
    }).join('');
}

function abrirModalNuevoTicket() {
    document.getElementById('form-nuevo-ticket').reset();
    document.getElementById('tkt-prioridad').value = 'MEDIA';
    document.getElementById('modal-nuevo-ticket').classList.remove('hidden');
    setTimeout(() => document.getElementById('tkt-dni')?.focus(), 80);
}

function cerrarModalNuevoTicket() {
    document.getElementById('modal-nuevo-ticket').classList.add('hidden');
}

async function crearTicket(e) {
    e.preventDefault();

    const payload = {
        solicitante_dni: document.getElementById('tkt-dni').value.trim(),
        solicitante_nombre: document.getElementById('tkt-solicitante').value.trim(),
        area_servicio: document.getElementById('tkt-area').value.trim(),
        categoria_id: parseInt(document.getElementById('tkt-categoria').value, 10) || 0,
        prioridad: document.getElementById('tkt-prioridad').value,
        rustdesk_id: document.getElementById('tkt-rustdesk-id').value.trim(),
        rustdesk_pass_temp: document.getElementById('tkt-rustdesk-pass').value.trim(),
        asunto: document.getElementById('tkt-asunto').value.trim(),
        descripcion: document.getElementById('tkt-descripcion').value.trim(),
        solicitante_wsp: (document.getElementById('tkt-wsp')?.value || '').trim(),
    };

    const res = await fetch('/api/soporte/tickets', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(payload)
    });
    const data = await res.json();

    if (data.status === 'ok') {
        cerrarModalNuevoTicket();
        Swal.fire({
            ...swalTktDark,
            icon: 'success',
            title: `Ticket ${data.codigo_ticket}`,
            text: 'Registrado y alertas disparadas en segundo plano.',
            timer: 1600,
            showConfirmButton: false
        });
        cargarTickets();
    } else {
        Swal.fire({
            ...swalTktDark,
            icon: 'error',
            title: 'Atención',
            text: data.message || 'No se pudo registrar el ticket'
        });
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

async function probarEnvioSimple() {
    const payload = {
        chat_id: '7237814383',
        correo: 'eloshades@gmail.com',
        texto: 'Hola, prueba de envio directo desde el panel de soporte UEI'
    };

    const res = await fetch('/api/soporte/probar-envio', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(payload)
    });
    const data = await res.json();

    Swal.fire({
        ...swalTktDark,
        icon: 'info',
        title: 'Resultado de prueba',
        html: `<div class="text-left text-xs space-y-1">
            <div><b>Telegram:</b> ${escHtml(data.tg || '-')}</div>
            <div><b>Gmail:</b> ${escHtml(data.gmail || '-')}</div>
        </div>`
    });
}