const swalPortalDark = {
    background: '#111827',
    color: '#f9fafb'
};

async function iniciarSesionPortal(e) {
    e.preventDefault();
    const username = document.getElementById('login-user').value.trim();
    const password = document.getElementById('login-pass').value;

    const res = await fetch('/api/login', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ username, password })
    });
    const data = await res.json();

    if (data.status === 'ok') {
        Swal.fire({
            ...swalPortalDark,
            icon: 'success',
            title: 'Acceso concedido',
            text: data.message,
            timer: 1000,
            showConfirmButton: false
        }).then(() => {
            window.location.href = data.redirect || '/equipos';
        });
    } else {
        Swal.fire({
            ...swalPortalDark,
            icon: 'error',
            title: 'Error de acceso',
            text: data.message || 'Credenciales inválidas'
        });
    }
}

async function consultarTicketPublico(e) {
    e.preventDefault();
    const codigo = document.getElementById('input-codigo-ticket').value.trim().toUpperCase();
    const cont = document.getElementById('resultado-consulta');
    const btn = document.getElementById('btn-consultar-tkt');

    if (!codigo) {
        cont.classList.add('hidden');
        return;
    }

    btn.disabled = true;
    cont.classList.remove('hidden');
    cont.innerHTML = `<div class="text-gray-400">Buscando ticket <span class="font-mono text-cyan-300">${escHtml(codigo)}</span>...</div>`;

    try {
        const res = await fetch(`/api/public/tickets/consultar/${encodeURIComponent(codigo)}`);
        const data = await res.json();

        if (!res.ok || data.status !== 'ok' || !data.ticket) {
            cont.innerHTML = `<div class="p-3 rounded-lg bg-red-500/10 border border-red-500/30 text-red-300">${escHtml(data.message || 'No se encontró ningún ticket con ese código.')}</div>`;
            return;
        }

        const t = data.ticket;
        const badge = badgeEstadoPublico(t.estado);
        const responsableTexto = t.asignado_cargo
            ? `${escHtml(t.asignado_nombre)} (${escHtml(t.asignado_cargo)})`
            : escHtml(t.asignado_nombre);

        const avisoHtml = t.ultimo_aviso
            ? `<div class="mt-2 pt-2 border-t border-gray-800 text-amber-300"><strong class="text-gray-400">Aviso de atención:</strong> ${escHtml(t.ultimo_aviso)}</div>`
            : '';

        const solucionHtml = t.solucion_detalle
            ? `<div class="mt-1.5 pt-1.5 border-t border-gray-800 text-green-300"><strong class="text-gray-400">Solución:</strong> ${escHtml(t.solucion_detalle)}</div>`
            : '';

        cont.innerHTML = `
            <div class="p-3.5 rounded-lg bg-gray-950 border border-gray-800 space-y-1.5">
                <div class="flex flex-wrap justify-between items-center gap-2">
                    <span class="font-mono font-bold text-cyan-300 text-sm">${escHtml(t.codigo_ticket)}</span>
                    ${badge}
                </div>
                <div class="font-semibold text-white">${escHtml(t.asunto)}</div>
                <div class="text-[11px] text-gray-400">
                    <span><b>Sistema:</b> ${escHtml(t.categoria_nombre)}</span> ·
                    <span><b>Área:</b> ${escHtml(t.area_servicio)}</span>
                </div>
                <div class="text-[11px] text-gray-400">
                    <span><b>Atiende:</b> ${responsableTexto}</span> ·
                    <span><b>Registrado:</b> <span class="font-mono">${escHtml(t.created_at)}</span></span>
                </div>
                ${avisoHtml}
                ${solucionHtml}
            </div>`;
    } catch (err) {
        cont.innerHTML = `<div class="p-3 rounded-lg bg-red-500/10 border border-red-500/30 text-red-300">Error de conexión al consultar el ticket.</div>`;
    } finally {
        btn.disabled = false;
    }
}

function badgeEstadoPublico(estado) {
    const e = (estado || 'PENDIENTE').toUpperCase();
    if (e === 'RESUELTO' || e === 'CERRADO') {
        return `<span class="px-2 py-0.5 rounded-full text-[10px] font-bold bg-green-500/20 text-green-300 border border-green-500/40">${escHtml(e)}</span>`;
    }
    if (e === 'EN_ATENCION') {
        return `<span class="px-2 py-0.5 rounded-full text-[10px] font-bold bg-amber-500/20 text-amber-300 border border-amber-500/40">EN ATENCIÓN</span>`;
    }
    return `<span class="px-2 py-0.5 rounded-full text-[10px] font-bold bg-red-500/20 text-red-300 border border-red-500/40">PENDIENTE</span>`;
}

function escHtml(str) {
    return String(str ?? '')
        .replace(/&/g, '&amp;')
        .replace(/</g, '&lt;')
        .replace(/>/g, '&gt;')
        .replace(/"/g, '&quot;');
}