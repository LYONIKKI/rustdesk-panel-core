function copiarID(id) {
    navigator.clipboard.writeText(id).then(() => {
        Swal.fire({
            toast: true,
            position: 'top-end',
            icon: 'success',
            title: `ID ${id} copiado al portapapeles`,
            showConfirmButton: false,
            timer: 2000,
            background: '#0f172a',
            color: '#f8fafc'
        });
    });
}

function copiarClaveServidor() {
    const key = "MgHErcR8g1dxwZmtjf5Mh8MIDl28q9vOM8Di2s8jyRE=";
    navigator.clipboard.writeText(key).then(() => {
        Swal.fire({
            icon: 'info',
            title: 'Key Pública Copiada',
            text: 'Lista para pegar en Configuración -> Red de cualquier cliente RustDesk.',
            background: '#0f172a',
            color: '#f8fafc',
            confirmButtonColor: '#2563eb'
        });
    });
}

function abrirModalNuevoEquipo() {
    Swal.fire({
        title: 'Registrar Equipo en Directorio',
        html: `
            <input id="swal-id" class="swal2-input" placeholder="ID RustDesk (ej. 22816019)">
            <input id="swal-host" class="swal2-input" placeholder="Área / PC (ej. Admisión Principal)">
            <input id="swal-ip" class="swal2-input" placeholder="IP Local (ej. 172.16.10.5)">
        `,
        background: '#0f172a',
        color: '#f8fafc',
        confirmButtonText: 'Guardar Equipo',
        confirmButtonColor: '#10b981',
        showCancelButton: true,
        cancelButtonText: 'Cancelar',
        preConfirm: () => {
            const id = document.getElementById('swal-id').value.trim();
            const hostname = document.getElementById('swal-host').value.trim();
            const ip_address = document.getElementById('swal-ip').value.trim();
            if (!id || !hostname) {
                Swal.showValidationMessage('El ID y el Área/Nombre son obligatorios');
                return false;
            }
            return { id, hostname, ip_address };
        }
    }).then((result) => {
        if (result.isConfirmed) {
            fetch('/api/nodes', {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify(result.value)
            })
            .then(res => res.json())
            .then(data => {
                if (data.status === 'ok') {
                    Swal.fire({
                        icon: 'success',
                        title: 'Registrado',
                        text: 'Equipo agregado al directorio',
                        background: '#0f172a',
                        color: '#f8fafc',
                        timer: 1500,
                        showConfirmButton: false
                    }).then(() => location.reload());
                } else {
                    Swal.fire('Error', data.message || 'No se pudo guardar', 'error');
                }
            });
        }
    });
}