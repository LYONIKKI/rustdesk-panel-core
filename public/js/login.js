async function iniciarSesion(e) {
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
            icon: 'success',
            title: 'Acceso concedido',
            text: data.message,
            timer: 1000,
            showConfirmButton: false,
            background: '#111827',
            color: '#f9fafb'
        }).then(() => {
            window.location.href = data.redirect || '/equipos';
        });
    } else {
        Swal.fire({
            icon: 'error',
            title: 'Error de acceso',
            text: data.message || 'Credenciales inválidas',
            background: '#111827',
            color: '#f9fafb'
        });
    }
}