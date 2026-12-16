const POR_PAGINA_EQUIPOS = 8;
let paginaActualEquipos = 1;

function obtenerFilasFiltradas() {
    const query = (document.getElementById('buscar-equipo')?.value || '').trim().toLowerCase();
    const filas = Array.from(document.querySelectorAll('#tabla-equipos-body tr.fila-equipo'));
    if (!query) return filas;
    return filas.filter(tr => (tr.dataset.search || '').toLowerCase().includes(query));
}

function renderizarTablaEquipos() {
    const todas = Array.from(document.querySelectorAll('#tabla-equipos-body tr.fila-equipo'));
    const filtradas = obtenerFilasFiltradas();
    const totalFiltradas = filtradas.length;
    const totalPaginas = Math.max(1, Math.ceil(totalFiltradas / POR_PAGINA_EQUIPOS));

    if (paginaActualEquipos > totalPaginas) {
        paginaActualEquipos = totalPaginas;
    }

    const inicio = (paginaActualEquipos - 1) * POR_PAGINA_EQUIPOS;
    const fin = inicio + POR_PAGINA_EQUIPOS;

    todas.forEach(tr => tr.classList.add('hidden'));
    filtradas.slice(inicio, fin).forEach(tr => tr.classList.remove('hidden'));

    let filaSinResultados = document.getElementById('fila-sin-resultados-equipos');
    if (todas.length > 0 && totalFiltradas === 0) {
        if (!filaSinResultados) {
            filaSinResultados = document.createElement('tr');
            filaSinResultados.id = 'fila-sin-resultados-equipos';
            filaSinResultados.innerHTML = `<td colspan="5" class="py-10 text-center text-gray-500">No se encontraron equipos con ese criterio de búsqueda.</td>`;
            document.getElementById('tabla-equipos-body').appendChild(filaSinResultados);
        }
        filaSinResultados.classList.remove('hidden');
    } else if (filaSinResultados) {
        filaSinResultados.classList.add('hidden');
    }

    const badgeTotal = document.getElementById('badge-total-equipos');
    if (badgeTotal) {
        badgeTotal.textContent = `Total: ${totalFiltradas}`;
    }

    const info = document.getElementById('info-paginacion-equipos');
    const lblPag = document.getElementById('pagina-actual-equipos');
    const btnPrev = document.getElementById('btn-prev-equipos');
    const btnNext = document.getElementById('btn-next-equipos');

    if (info) {
        const desde = totalFiltradas === 0 ? 0 : inicio + 1;
        const hasta = Math.min(fin, totalFiltradas);
        info.textContent = `Mostrando ${desde} - ${hasta} de ${totalFiltradas}`;
    }
    if (lblPag) lblPag.textContent = `${paginaActualEquipos} / ${totalPaginas}`;
    if (btnPrev) btnPrev.disabled = paginaActualEquipos <= 1;
    if (btnNext) btnNext.disabled = paginaActualEquipos >= totalPaginas;
}

function filtrarEquipos() {
    paginaActualEquipos = 1;
    renderizarTablaEquipos();
}

function cambiarPaginaEquipos(delta) {
    paginaActualEquipos += delta;
    if (paginaActualEquipos < 1) paginaActualEquipos = 1;
    renderizarTablaEquipos();
}

function abrirModalAgregar() {
    document.getElementById('form-agregar').reset();
    document.getElementById('modal-agregar').classList.remove('hidden');
}

function abrirModalEditar(id, hostname, ip) {
    document.getElementById('edit-id').value = id;
    document.getElementById('edit-hostname').value = hostname;
    document.getElementById('edit-ip').value = ip;
    document.getElementById('modal-editar').classList.remove('hidden');
}

function cerrarModal(modalId) {
    document.getElementById(modalId).classList.add('hidden');
}

async function copiarAlPortapapeles(texto) {
    if (navigator.clipboard && typeof navigator.clipboard.writeText === 'function') {
        await navigator.clipboard.writeText(texto);
        return;
    }

    const textarea = document.createElement('textarea');
    textarea.value = texto;
    textarea.setAttribute('readonly', '');
    textarea.style.position = 'fixed';
    textarea.style.left = '-9999px';
    document.body.appendChild(textarea);
    textarea.select();

    const ok = document.execCommand('copy');
    document.body.removeChild(textarea);
    if (!ok) {
        throw new Error('No se pudo copiar al portapapeles');
    }
}

function copiarID(id) {
    copiarAlPortapapeles(id)
        .then(() => {
            Swal.fire({
                toast: true,
                position: 'top-end',
                icon: 'success',
                title: `ID ${id} copiado`,
                showConfirmButton: false,
                timer: 1800,
                background: '#111827',
                color: '#f9fafb'
            });
        })
        .catch(() => {
            Swal.fire({
                icon: 'error',
                title: 'Error al copiar',
                text: 'No se pudo copiar el ID automáticamente.',
                background: '#111827',
                color: '#f9fafb'
            });
        });
}

function copiarClaveServidor() {
    const key = "MgHErcR8g1dxwZmtjf5Mh8MIDl28q9vOM8Di2s8jyRE=";
    copiarAlPortapapeles(key)
        .then(() => {
            Swal.fire({
                icon: 'info',
                title: 'Key Pública Copiada',
                text: 'Lista para pegar en Configuración -> Red de cualquier cliente RustDesk.',
                background: '#111827',
                color: '#f9fafb',
                confirmButtonColor: '#d97706'
            });
        })
        .catch(() => {
            Swal.fire({
                icon: 'error',
                title: 'Error al copiar',
                text: 'No se pudo copiar la Key Pública automáticamente.',
                background: '#111827',
                color: '#f9fafb'
            });
        });
}

async function guardarEquipo(e) {
    e.preventDefault();
    const payload = {
        id: document.getElementById('add-id').value.trim(),
        hostname: document.getElementById('add-hostname').value.trim(),
        ip_address: document.getElementById('add-ip').value.trim()
    };

    const res = await fetch('/api/equipos', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(payload)
    });
    const data = await res.json();

    if (data.status === 'ok') {
        cerrarModal('modal-agregar');
        Swal.fire({ icon: 'success', title: 'Guardado', text: data.message, timer: 1200, showConfirmButton: false, background: '#111827', color: '#f9fafb' })
            .then(() => location.reload());
    } else {
        Swal.fire({ icon: 'error', title: 'Atención', text: data.message, background: '#111827', color: '#f9fafb' });
    }
}

async function actualizarEquipo(e) {
    e.preventDefault();
    const id = document.getElementById('edit-id').value.trim();
    const payload = {
        hostname: document.getElementById('edit-hostname').value.trim(),
        ip_address: document.getElementById('edit-ip').value.trim()
    };

    const res = await fetch(`/api/equipos/${encodeURIComponent(id)}`, {
        method: 'PUT',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(payload)
    });
    const data = await res.json();

    if (data.status === 'ok') {
        cerrarModal('modal-editar');
        Swal.fire({ icon: 'success', title: 'Actualizado', text: data.message, timer: 1200, showConfirmButton: false, background: '#111827', color: '#f9fafb' })
            .then(() => location.reload());
    } else {
        Swal.fire({ icon: 'error', title: 'Error', text: data.message, background: '#111827', color: '#f9fafb' });
    }
}

function eliminarEquipo(id, hostname) {
    Swal.fire({
        title: '¿Eliminar equipo?',
        text: `Se quitará "${hostname}" (${id}) del directorio.`,
        icon: 'warning',
        showCancelButton: true,
        confirmButtonColor: '#dc2626',
        cancelButtonColor: '#374151',
        confirmButtonText: 'Sí, eliminar',
        cancelButtonText: 'Cancelar',
        background: '#111827',
        color: '#f9fafb'
    }).then(async (result) => {
        if (result.isConfirmed) {
            const res = await fetch(`/api/equipos/${encodeURIComponent(id)}`, { method: 'DELETE' });
            const data = await res.json();
            if (data.status === 'ok') {
                Swal.fire({ icon: 'success', title: 'Eliminado', timer: 1100, showConfirmButton: false, background: '#111827', color: '#f9fafb' })
                    .then(() => location.reload());
            } else {
                Swal.fire({ icon: 'error', title: 'Error', text: data.message, background: '#111827', color: '#f9fafb' });
            }
        }
    });
}

document.addEventListener('DOMContentLoaded', renderizarTablaEquipos);