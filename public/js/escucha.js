const POR_PAGINA_PEERS = 8;
let paginaActualPeers = 1;
let peersCache = [];

function obtenerPeersFiltrados() {
    const query = (document.getElementById('buscar-peer')?.value || '').trim().toLowerCase();
    if (!query) return peersCache;
    return peersCache.filter(p => {
        const texto = `${p.id || ''} ${p.hostname || ''} ${p.username || ''} ${p.os || ''}`.toLowerCase();
        return texto.includes(query);
    });
}

function renderizarTablaPeers() {
    const tbody = document.getElementById('tabla-peers');
    const contador = document.getElementById('contador-peers');
    const info = document.getElementById('info-paginacion-peers');
    const lblPag = document.getElementById('pagina-actual-peers');
    const btnPrev = document.getElementById('btn-prev-peers');
    const btnNext = document.getElementById('btn-next-peers');

    const filtrados = obtenerPeersFiltrados();
    const totalFiltrados = filtrados.length;
    const totalPaginas = Math.max(1, Math.ceil(totalFiltrados / POR_PAGINA_PEERS));

    if (paginaActualPeers > totalPaginas) {
        paginaActualPeers = totalPaginas;
    }

    if (contador) {
        contador.textContent = `Detectados: ${totalFiltrados}`;
    }

    if (totalFiltrados === 0) {
        tbody.innerHTML = `
            <tr>
                <td colspan="5" class="py-12 text-center text-gray-500">
                    ${peersCache.length === 0
                        ? 'Ningún equipo detectado aún en db_v2.sqlite3. Abre RustDesk en una PC cliente.'
                        : 'No hay nodos que coincidan con tu búsqueda.'}
                </td>
            </tr>`;
        if (info) info.textContent = 'Mostrando 0 de 0';
        if (lblPag) lblPag.textContent = '1 / 1';
        if (btnPrev) btnPrev.disabled = true;
        if (btnNext) btnNext.disabled = true;
        return;
    }

    const inicio = (paginaActualPeers - 1) * POR_PAGINA_PEERS;
    const fin = inicio + POR_PAGINA_PEERS;
    const paginaItems = filtrados.slice(inicio, fin);

    tbody.innerHTML = paginaItems.map(p => {
        const botonAccion = p.registrado
            ? `<span class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-lg text-xs font-semibold bg-blue-900/40 text-blue-300 border border-blue-700/60 cursor-default">
                   <i class="fas fa-check"></i> Registrado
               </span>`
            : `<button onclick="abrirModalAsignar('${p.id}', '${(p.hostname || '').replace(/'/g, '')}')" class="px-3 py-1.5 bg-green-600 hover:bg-green-500 text-white rounded-lg text-xs font-semibold transition shadow">
                   <i class="fas fa-database mr-1"></i> Registrar
               </button>`;

        return `
            <tr class="hover:bg-gray-800/50 transition">
                <td class="py-4 px-6">
                    <span class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-full text-xs font-semibold bg-green-900/50 text-green-400 border border-green-600">
                        <span class="w-2 h-2 rounded-full bg-green-400"></span>
                        Registrado en Server
                    </span>
                </td>
                <td class="py-4 px-6 font-mono font-bold text-green-400">${p.id}</td>
                <td class="py-4 px-6 text-gray-200 font-medium">${p.hostname || 'Sin nombre'}</td>
                <td class="py-4 px-6 text-gray-400 text-xs">${p.username || '-'} / ${p.os || 'Windows'}</td>
                <td class="py-4 px-6 text-right">${botonAccion}</td>
            </tr>
        `;
    }).join('');

    if (info) {
        info.textContent = `Mostrando ${inicio + 1} - ${Math.min(fin, totalFiltrados)} de ${totalFiltrados}`;
    }
    if (lblPag) lblPag.textContent = `${paginaActualPeers} / ${totalPaginas}`;
    if (btnPrev) btnPrev.disabled = paginaActualPeers <= 1;
    if (btnNext) btnNext.disabled = paginaActualPeers >= totalPaginas;
}

async function cargarPeers() {
    try {
        const res = await fetch('/api/escucha/peers');
        const data = await res.json();
        peersCache = Array.isArray(data.peers) ? data.peers : [];
        renderizarTablaPeers();
    } catch (err) {
        console.error('Error escuchando peers:', err);
    }
}

function filtrarPeers() {
    paginaActualPeers = 1;
    renderizarTablaPeers();
}

function cambiarPaginaPeers(delta) {
    paginaActualPeers += delta;
    if (paginaActualPeers < 1) paginaActualPeers = 1;
    renderizarTablaPeers();
}

function abrirModalAsignar(id, hostname) {
    document.getElementById('asig-id').value = id;
    document.getElementById('asig-hostname').value = hostname;
    document.getElementById('asig-ip').value = '';
    document.getElementById('modal-asignar').classList.remove('hidden');
}

function cerrarModalAsignar() {
    document.getElementById('modal-asignar').classList.add('hidden');
}

async function confirmarAsignacion(e) {
    e.preventDefault();
    const payload = {
        id: document.getElementById('asig-id').value.trim(),
        hostname: document.getElementById('asig-hostname').value.trim(),
        ip_address: document.getElementById('asig-ip').value.trim()
    };

    const res = await fetch('/api/equipos', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(payload)
    });
    const data = await res.json();

    if (data.status === 'ok') {
        cerrarModalAsignar();
        Swal.fire({
            icon: 'success',
            title: 'Equipo Registrado',
            text: 'Ya aparece en tu tabla de Equipos Registrados.',
            timer: 1400,
            showConfirmButton: false,
            background: '#111827',
            color: '#f9fafb'
        });
        cargarPeers();
    } else {
        Swal.fire({ icon: 'error', title: 'Atención', text: data.message, background: '#111827', color: '#f9fafb' });
    }
}

cargarPeers();
setInterval(cargarPeers, 5000);