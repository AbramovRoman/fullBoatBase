--
-- PostgreSQL database dump
--

\restrict ZqcZoPijVOQsfkbWl5cKwVymWEe8ov9PciHlkZuygXvR9rbOBqGErRwQHTNtVMr

-- Dumped from database version 18.4
-- Dumped by pg_dump version 18.4

SET statement_timeout = 0;
SET lock_timeout = 0;
SET idle_in_transaction_session_timeout = 0;
SET transaction_timeout = 0;
SET client_encoding = 'UTF8';
SET standard_conforming_strings = on;
SELECT pg_catalog.set_config('search_path', '', false);
SET check_function_bodies = false;
SET xmloption = content;
SET client_min_messages = warning;
SET row_security = off;

SET default_tablespace = '';

SET default_table_access_method = heap;

--
-- Name: boats; Type: TABLE; Schema: public; Owner: boatbase
--

CREATE TABLE public.boats (
    id integer NOT NULL,
    state_number character varying(20) NOT NULL,
    trailer_number character varying(20) NOT NULL,
    owner_full_name character varying(255) NOT NULL,
    created_at timestamp without time zone DEFAULT now()
);


ALTER TABLE public.boats OWNER TO boatbase;

--
-- Name: boats_id_seq; Type: SEQUENCE; Schema: public; Owner: boatbase
--

CREATE SEQUENCE public.boats_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE public.boats_id_seq OWNER TO boatbase;

--
-- Name: boats_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: boatbase
--

ALTER SEQUENCE public.boats_id_seq OWNED BY public.boats.id;


--
-- Name: gateway_schema_migrations; Type: TABLE; Schema: public; Owner: boatbase
--

CREATE TABLE public.gateway_schema_migrations (
    version bigint NOT NULL,
    dirty boolean NOT NULL
);


ALTER TABLE public.gateway_schema_migrations OWNER TO boatbase;

--
-- Name: queue; Type: TABLE; Schema: public; Owner: boatbase
--

CREATE TABLE public.queue (
    id integer NOT NULL,
    state_number character varying(20) NOT NULL,
    trailer_number character varying(20) NOT NULL,
    return_time character varying(10) NOT NULL,
    return_date character varying(20) NOT NULL,
    swimming_area character varying(100) NOT NULL,
    status character varying(20) DEFAULT 'waiting_launch'::character varying NOT NULL,
    created_at timestamp without time zone DEFAULT now()
);


ALTER TABLE public.queue OWNER TO boatbase;

--
-- Name: queue_id_seq; Type: SEQUENCE; Schema: public; Owner: boatbase
--

CREATE SEQUENCE public.queue_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


ALTER SEQUENCE public.queue_id_seq OWNER TO boatbase;

--
-- Name: queue_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: boatbase
--

ALTER SEQUENCE public.queue_id_seq OWNED BY public.queue.id;


--
-- Name: queue_schema_migrations; Type: TABLE; Schema: public; Owner: boatbase
--

CREATE TABLE public.queue_schema_migrations (
    version bigint NOT NULL,
    dirty boolean NOT NULL
);


ALTER TABLE public.queue_schema_migrations OWNER TO boatbase;

--
-- Name: boats id; Type: DEFAULT; Schema: public; Owner: boatbase
--

ALTER TABLE ONLY public.boats ALTER COLUMN id SET DEFAULT nextval('public.boats_id_seq'::regclass);


--
-- Name: queue id; Type: DEFAULT; Schema: public; Owner: boatbase
--

ALTER TABLE ONLY public.queue ALTER COLUMN id SET DEFAULT nextval('public.queue_id_seq'::regclass);


--
-- Data for Name: boats; Type: TABLE DATA; Schema: public; Owner: boatbase
--

COPY public.boats (id, state_number, trailer_number, owner_full_name, created_at) FROM stdin;
1	A123MM	ADMIN-1	Администратор яхт-клуба	2026-06-01 02:41:49.294136
2	B456OP	TR-456	Иван Петров	2026-06-01 02:41:49.294136
3	C789KT	TR-789	Анна Соколова	2026-06-01 02:41:49.294136
\.


--
-- Data for Name: gateway_schema_migrations; Type: TABLE DATA; Schema: public; Owner: boatbase
--

COPY public.gateway_schema_migrations (version, dirty) FROM stdin;
2	f
\.


--
-- Data for Name: queue; Type: TABLE DATA; Schema: public; Owner: boatbase
--

COPY public.queue (id, state_number, trailer_number, return_time, return_date, swimming_area, status, created_at) FROM stdin;
1		76	13:40	2026-12-06	КАЗАЧИЙ	on_base	2026-06-01 02:43:26.308774
2	B456OP	100	16:00	2026-12-06	хуйня	on_base	2026-06-01 02:45:29.995207
3	B456OP	-	-	-	-	on_base	2026-06-01 03:28:58.296816
4	B456OP	76	13:40	2026-12-06	КАЗАЧИЙ	on_base	2026-06-01 03:29:48.306589
5	B456OP	76	13:40	2026-12-06	КАЗАЧИЙ	on_base	2026-06-03 15:40:17.463814
6	B456OP	76	13:40	2026-12-06	КАЗАЧИЙ	on_base	2026-06-03 15:43:25.969641
7	B456OP	76	13:40	2026-12-06	КАЗАЧИЙ	on_base	2026-06-03 23:07:20.296835
\.


--
-- Data for Name: queue_schema_migrations; Type: TABLE DATA; Schema: public; Owner: boatbase
--

COPY public.queue_schema_migrations (version, dirty) FROM stdin;
3	f
\.


--
-- Name: boats_id_seq; Type: SEQUENCE SET; Schema: public; Owner: boatbase
--

SELECT pg_catalog.setval('public.boats_id_seq', 3, true);


--
-- Name: queue_id_seq; Type: SEQUENCE SET; Schema: public; Owner: boatbase
--

SELECT pg_catalog.setval('public.queue_id_seq', 7, true);


--
-- Name: boats boats_pkey; Type: CONSTRAINT; Schema: public; Owner: boatbase
--

ALTER TABLE ONLY public.boats
    ADD CONSTRAINT boats_pkey PRIMARY KEY (id);


--
-- Name: boats boats_state_number_key; Type: CONSTRAINT; Schema: public; Owner: boatbase
--

ALTER TABLE ONLY public.boats
    ADD CONSTRAINT boats_state_number_key UNIQUE (state_number);


--
-- Name: gateway_schema_migrations gateway_schema_migrations_pkey; Type: CONSTRAINT; Schema: public; Owner: boatbase
--

ALTER TABLE ONLY public.gateway_schema_migrations
    ADD CONSTRAINT gateway_schema_migrations_pkey PRIMARY KEY (version);


--
-- Name: queue queue_pkey; Type: CONSTRAINT; Schema: public; Owner: boatbase
--

ALTER TABLE ONLY public.queue
    ADD CONSTRAINT queue_pkey PRIMARY KEY (id);


--
-- Name: queue_schema_migrations queue_schema_migrations_pkey; Type: CONSTRAINT; Schema: public; Owner: boatbase
--

ALTER TABLE ONLY public.queue_schema_migrations
    ADD CONSTRAINT queue_schema_migrations_pkey PRIMARY KEY (version);


--
-- Name: idx_queue_state_number; Type: INDEX; Schema: public; Owner: boatbase
--

CREATE INDEX idx_queue_state_number ON public.queue USING btree (state_number);


--
-- Name: idx_queue_status_created_at; Type: INDEX; Schema: public; Owner: boatbase
--

CREATE INDEX idx_queue_status_created_at ON public.queue USING btree (status, created_at);


--
-- PostgreSQL database dump complete
--

\unrestrict ZqcZoPijVOQsfkbWl5cKwVymWEe8ov9PciHlkZuygXvR9rbOBqGErRwQHTNtVMr

