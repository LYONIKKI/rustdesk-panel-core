const swalPubDark = {
    background: '#111827',
    color: '#f9fafb'
};

document.addEventListener('DOMContentLoaded', async () => {
    try {
        const res = await fetch('/api/public/categorias');
        const data = await res.json();
        const sel = document.getElementById('pub-categoria');
        if (res.ok && data.status === 'ok' && Array.isArray(data.categorias)) {
            sel.innerHTML = '<option value="">Seleccione sistema u opción...</option>' +
                data.categorias.map(c =>
                    `<option value="${c.id}" data-prio="${escAttr(c.prioridad_defecto || 'MEDIA')}">${escHtml(c.nombre)} (${escHtml(c.tipo_opcion || 'SOPORTE')})</option>`
                ).join('');
        } else {
            sel.innerHTML = '<option value="">Sin opciones disponibles</option>';
        }
    } catch (e) {
        console.error('Error cargando categorías:', e);
    }
});

function aplicarPrioridadPublica() {
    const sel = document.getElementById('pub-categoria');
    const prio = sel.options[sel.selectedIndex]?.dataset?.prio;
    if (prio) {
        document.getElementById('pub-prioridad').value = prio.toUpperCase();
    }
}

async function enviarTicketPublico(e) {
    e.preventDefault();
    const btn = document.getElementById('btn-enviar-pub');
    btn.disabled = true;

    const selCat = document.getElementById('pub-categoria');
    const catTexto = selCat.options[selCat.selectedIndex]?.text || '';

    const payload = {
        solicitante_dni: document.getElementById('pub-dni').value.trim(),
        solicitante_nombre: document.getElementById('pub-nombre').value.trim(),
        area_servicio: document.getElementById('pub-area').value.trim(),
        solicitante_wsp: document.getElementById('pub-wsp').value.trim(),
        categoria_id: parseInt(selCat.value, 10) || 0,
        prioridad: document.getElementById('pub-prioridad').value,
        rustdesk_id: document.getElementById('pub-rustdesk-id').value.trim(),
        rustdesk_pass_temp: document.getElementById('pub-rustdesk-pass').value.trim(),
        asunto: document.getElementById('pub-asunto').value.trim(),
        descripcion: document.getElementById('pub-descripcion').value.trim()
    };

    try {
        const res = await fetch('/api/public/tickets', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify(payload)
        });
        const data = await res.json();

        if (data.status === 'ok') {
            document.getElementById('v-codigo').textContent = data.codigo_ticket;
            document.getElementById('v-fecha').textContent = new Date().toLocaleString('es-PE');
            document.getElementById('v-nombre').textContent = payload.solicitante_nombre || `DNI ${payload.solicitante_dni}`;
            document.getElementById('v-area').textContent = payload.area_servicio;
            document.getElementById('v-categoria').textContent = catTexto;
            document.getElementById('v-asunto').textContent = payload.asunto;

            document.getElementById('form-public-ticket').classList.add('hidden');
            document.getElementById('voucher-ticket').classList.remove('hidden');

            Swal.fire({
                ...swalPubDark,
                icon: 'success',
                title: `Ticket ${data.codigo_ticket}`,
                text: 'Ya puedes imprimir o guardar tu constancia en PDF.',
                timer: 1800,
                showConfirmButton: false
            });
        } else {
            Swal.fire({
                ...swalPubDark,
                icon: 'error',
                title: 'Atención',
                text: data.message || 'No se pudo registrar tu ticket'
            });
        }
    } catch (err) {
        Swal.fire({ ...swalPubDark, icon: 'error', title: 'Error de red', text: 'Intenta nuevamente.' });
    } finally {
        btn.disabled = false;
    }
}

function nuevoTicketDesdeVoucher() {
    document.getElementById('form-public-ticket').reset();
    document.getElementById('voucher-ticket').classList.add('hidden');
    document.getElementById('form-public-ticket').classList.remove('hidden');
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