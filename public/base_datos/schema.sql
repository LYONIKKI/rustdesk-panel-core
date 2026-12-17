-- ============================================================================
-- ESQUEMA DE BASE DE DATOS: RUSTDESK PANEL + SOPORTE / INCIDENCIAS
-- Motor: PostgreSQL (uei_sistemas) — Esquema: public
-- ============================================================================

-- 1. Estaciones remotas RustDesk
CREATE TABLE IF NOT EXISTS public.rustdesk_nodes (
	id varchar(50) NOT NULL,
	hostname varchar(150) NULL,
	ip_address varchar(50) NULL,
	status varchar(50) DEFAULT 'Desconectado'::character varying NULL,
	updated_at timestamp DEFAULT CURRENT_TIMESTAMP NULL,
	CONSTRAINT rustdesk_nodes_pkey PRIMARY KEY (id)
);

-- 2. Usuarios del panel y soporte (SUPERADMIN, ADMIN, SOPORTE)
CREATE TABLE IF NOT EXISTS public.rustdesk_users (
	id serial4 NOT NULL,
	username varchar(80) NOT NULL,
	password_hash varchar(255) NOT NULL,
	nombre_completo varchar(150) NOT NULL,
	activo bool DEFAULT true NULL,
	created_at timestamp DEFAULT CURRENT_TIMESTAMP NULL,
	rol varchar(20) DEFAULT 'SOPORTE'::character varying NOT NULL,
	correo varchar(150) NULL,
	telefono_wsp varchar(30) NULL,
	CONSTRAINT rustdesk_users_pkey PRIMARY KEY (id),
	CONSTRAINT rustdesk_users_username_key UNIQUE (username)
);

-- 3. Catálogo de opciones / categorías de soporte
CREATE TABLE IF NOT EXISTS public.soporte_categorias (
	id serial4 NOT NULL,
	nombre varchar(120) NOT NULL,
	descripcion varchar(255) NULL,
	prioridad_defecto varchar(20) DEFAULT 'MEDIA'::character varying NOT NULL,
	activo bool DEFAULT true NULL,
	created_at timestamp DEFAULT CURRENT_TIMESTAMP NULL,
	CONSTRAINT soporte_categorias_pkey PRIMARY KEY (id),
	CONSTRAINT soporte_categorias_nombre_key UNIQUE (nombre)
);

-- 4. Asignación de personal de soporte a categorías
CREATE TABLE IF NOT EXISTS public.soporte_asignaciones (
	id serial4 NOT NULL,
	user_id int4 NOT NULL,
	categoria_id int4 NOT NULL,
	created_at timestamp DEFAULT CURRENT_TIMESTAMP NULL,
	CONSTRAINT soporte_asignaciones_pkey PRIMARY KEY (id),
	CONSTRAINT soporte_asignaciones_user_cat_key UNIQUE (user_id, categoria_id),
	CONSTRAINT soporte_asignaciones_user_fkey FOREIGN KEY (user_id) REFERENCES public.rustdesk_users(id) ON DELETE CASCADE,
	CONSTRAINT soporte_asignaciones_categoria_fkey FOREIGN KEY (categoria_id) REFERENCES public.soporte_categorias(id) ON DELETE CASCADE
);

-- 5. Secuencia y tabla de tickets (formato correlativo 2026-000001)
CREATE SEQUENCE IF NOT EXISTS public.soporte_ticket_correlativo_seq
	INCREMENT BY 1
	MINVALUE 1
	START 1
	CACHE 1
	NO CYCLE;

CREATE TABLE IF NOT EXISTS public.soporte_tickets (
	id serial4 NOT NULL,
	codigo_ticket varchar(20) NOT NULL,
	solicitante_dni varchar(20) NOT NULL,
	solicitante_nombre varchar(150) NULL,
	area_servicio varchar(120) NOT NULL,
	categoria_id int4 NULL,
	rustdesk_id varchar(50) NULL,
	rustdesk_pass_temp varchar(40) NULL,
	prioridad varchar(20) DEFAULT 'MEDIA'::character varying NOT NULL,
	asunto varchar(200) NOT NULL,
	descripcion text NOT NULL,
	estado varchar(25) DEFAULT 'PENDIENTE'::character varying NOT NULL,
	asignado_user_id int4 NULL,
	solucion_detalle text NULL,
	created_at timestamp DEFAULT CURRENT_TIMESTAMP NULL,
	attended_at timestamp NULL,
	closed_at timestamp NULL,
	CONSTRAINT soporte_tickets_pkey PRIMARY KEY (id),
	CONSTRAINT soporte_tickets_codigo_key UNIQUE (codigo_ticket),
	CONSTRAINT soporte_tickets_categoria_fkey FOREIGN KEY (categoria_id) REFERENCES public.soporte_categorias(id) ON DELETE SET NULL,
	CONSTRAINT soporte_tickets_asignado_fkey FOREIGN KEY (asignado_user_id) REFERENCES public.rustdesk_users(id) ON DELETE SET NULL
);

-- 6. Bitácora / historial de movimientos por ticket
CREATE TABLE IF NOT EXISTS public.soporte_ticket_historial (
	id serial4 NOT NULL,
	ticket_id int4 NOT NULL,
	actor_user_id int4 NULL,
	actor_etiqueta varchar(120) NOT NULL,
	accion varchar(50) NOT NULL,
	comentario text NULL,
	created_at timestamp DEFAULT CURRENT_TIMESTAMP NULL,
	CONSTRAINT soporte_ticket_historial_pkey PRIMARY KEY (id),
	CONSTRAINT soporte_ticket_historial_ticket_fkey FOREIGN KEY (ticket_id) REFERENCES public.soporte_tickets(id) ON DELETE CASCADE,
	CONSTRAINT soporte_ticket_historial_actor_fkey FOREIGN KEY (actor_user_id) REFERENCES public.rustdesk_users(id) ON DELETE SET NULL
);

-- Semilla inicial de categorías de soporte (idempotente)
INSERT INTO public.soporte_categorias (nombre, descripcion, prioridad_defecto, activo)
VALUES
	('SisGalenPlus', 'Soporte y fallas en módulos clínicos, Caja, Farmacia, Admisión o Cuentas', 'ALTA', true),
	('Cero Papel (Sistemas UEI)', 'Incidencias o mejoras en Laboratorio, Banco de Sangre, Emergencia u otros sistemas propios', 'ALTA', true),
	('SIGA / Infinit', 'Soporte y consultas en módulos administrativos o logísticos', 'MEDIA', true),
	('Red e Impresoras', 'Conectividad, punto de red, impresoras térmicas o de red y periféricos', 'ALTA', true),
	('Instalación / Actualización de Software', 'Instalación de programas, drivers, ofimática o actualizaciones', 'MEDIA', true),
	('Otros / Soporte General', 'Otras incidencias o consultas técnicas del área', 'BAJA', true)
ON CONFLICT (nombre) DO NOTHING;

-- 1. Catálogo de opciones / sistemas / tipos de soporte
CREATE TABLE IF NOT EXISTS soporte_opciones (
    id SERIAL PRIMARY KEY,
    tipo_opcion VARCHAR(30) NOT NULL DEFAULT 'SOPORTE', -- SISTEMA | SOPORTE | INSTALACION_SISTEMA
    nombre VARCHAR(120) NOT NULL UNIQUE,
    descripcion TEXT DEFAULT '',
    prioridad_defecto VARCHAR(20) DEFAULT 'MEDIA',
    activo BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- 2. Tabla pivote de asignación: qué opción/sistema atiende cada usuario
CREATE TABLE IF NOT EXISTS soporte_asignaciones (
    id SERIAL PRIMARY KEY,
    user_id INTEGER NOT NULL,
    opcion_id INTEGER NOT NULL REFERENCES soporte_opciones(id) ON DELETE CASCADE,
    notificar_tg BOOLEAN NOT NULL DEFAULT TRUE,
    notificar_correo BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(user_id, opcion_id)
);

ALTER TABLE public.rustdesk_users
	ADD COLUMN IF NOT EXISTS dni varchar(15) NULL,
	ADD COLUMN IF NOT EXISTS celular varchar(20) NULL;

-- Agregar tipo_opcion a soporte_categorias (SISTEMA | SOPORTE | INSTALACION_SISTEMA)
ALTER TABLE public.soporte_categorias
	ADD COLUMN IF NOT EXISTS tipo_opcion varchar(30) DEFAULT 'SOPORTE'::character varying NOT NULL;

-- Agregar flags de notificación por asignación
ALTER TABLE public.soporte_asignaciones
	ADD COLUMN IF NOT EXISTS notificar_tg bool DEFAULT true NOT NULL,
	ADD COLUMN IF NOT EXISTS notificar_correo bool DEFAULT true NOT NULL;

ALTER TABLE public.soporte_tickets
ADD COLUMN IF NOT EXISTS solicitante_wsp VARCHAR(20) DEFAULT '';

ALTER TABLE public.soporte_tickets
ADD COLUMN IF NOT EXISTS equipo_id INTEGER NULL,
ADD COLUMN IF NOT EXISTS equipo_referencia VARCHAR(120) DEFAULT '',
ADD COLUMN IF NOT EXISTS estado_equipo VARCHAR(40) DEFAULT '',
ADD COLUMN IF NOT EXISTS recomendacion_soporte TEXT DEFAULT '';

CREATE TABLE IF NOT EXISTS public.otros_equipos (
    id SERIAL PRIMARY KEY,
    tipo_equipo VARCHAR(40) NOT NULL DEFAULT 'IMPRESORA', -- IMPRESORA | ESCANER | RED | OTRO
    nombre_equipo VARCHAR(150) NOT NULL,
    area_servicio VARCHAR(120) DEFAULT '',
    marca_modelo VARCHAR(120) DEFAULT '',
    serie_codigo VARCHAR(80) DEFAULT '',
    ip_address VARCHAR(45) DEFAULT '',
    estado VARCHAR(40) NOT NULL DEFAULT 'OPERATIVO',
    observacion TEXT DEFAULT '',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);