--
-- PostgreSQL database dump
--


-- Dumped from database version 16.16
-- Dumped by pg_dump version 16.16

SET statement_timeout = 0;
SET lock_timeout = 0;
SET idle_in_transaction_session_timeout = 0;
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
-- Name: oc_accounts; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.oc_accounts (
    uid character varying(64) DEFAULT ''::character varying NOT NULL,
    data text DEFAULT ''::text NOT NULL
);


--
-- Name: oc_addressbookchanges; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.oc_addressbookchanges (
    id bigint NOT NULL,
    uri character varying(255) DEFAULT NULL::character varying,
    synctoken integer DEFAULT 1 NOT NULL,
    addressbookid bigint NOT NULL,
    operation smallint NOT NULL,
    created_at integer DEFAULT 0 NOT NULL
);


--
-- Name: oc_addressbookchanges_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.oc_addressbookchanges_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: oc_addressbookchanges_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.oc_addressbookchanges_id_seq OWNED BY public.oc_addressbookchanges.id;


--
-- Name: oc_addressbooks; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.oc_addressbooks (
    id bigint NOT NULL,
    principaluri character varying(255) DEFAULT NULL::character varying,
    displayname character varying(255) DEFAULT NULL::character varying,
    uri character varying(255) DEFAULT NULL::character varying,
    description character varying(255) DEFAULT NULL::character varying,
    synctoken integer DEFAULT 1 NOT NULL
);


--
-- Name: oc_addressbooks_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.oc_addressbooks_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: oc_addressbooks_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.oc_addressbooks_id_seq OWNED BY public.oc_addressbooks.id;


--
-- Name: oc_authtoken; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.oc_authtoken (
    id bigint NOT NULL,
    uid character varying(64) DEFAULT ''::character varying NOT NULL,
    login_name character varying(255) DEFAULT ''::character varying NOT NULL,
    password text,
    name text DEFAULT ''::text NOT NULL,
    token character varying(200) DEFAULT ''::character varying NOT NULL,
    type smallint DEFAULT 0,
    remember smallint DEFAULT 0,
    last_activity integer DEFAULT 0,
    last_check integer DEFAULT 0,
    scope text,
    expires integer,
    private_key text,
    public_key text,
    version smallint DEFAULT 1 NOT NULL,
    password_invalid boolean DEFAULT false,
    password_hash character varying(255) DEFAULT NULL::character varying
);


--
-- Name: oc_authtoken_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.oc_authtoken_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: oc_authtoken_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.oc_authtoken_id_seq OWNED BY public.oc_authtoken.id;


--
-- Name: oc_calendarchanges; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.oc_calendarchanges (
    id bigint NOT NULL,
    uri character varying(255) DEFAULT NULL::character varying,
    synctoken integer DEFAULT 1 NOT NULL,
    calendarid bigint NOT NULL,
    operation smallint NOT NULL,
    calendartype integer DEFAULT 0 NOT NULL,
    created_at integer DEFAULT 0 NOT NULL
);


--
-- Name: oc_calendarchanges_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.oc_calendarchanges_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: oc_calendarchanges_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.oc_calendarchanges_id_seq OWNED BY public.oc_calendarchanges.id;


--
-- Name: oc_calendarobjects; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.oc_calendarobjects (
    id bigint NOT NULL,
    calendardata bytea,
    uri character varying(255) DEFAULT NULL::character varying,
    calendarid bigint NOT NULL,
    lastmodified integer,
    etag character varying(32) DEFAULT NULL::character varying,
    size bigint NOT NULL,
    componenttype character varying(8) DEFAULT NULL::character varying,
    firstoccurence bigint,
    lastoccurence bigint,
    uid character varying(512) DEFAULT NULL::character varying,
    classification integer DEFAULT 0,
    calendartype integer DEFAULT 0 NOT NULL,
    deleted_at integer
);


--
-- Name: oc_calendarobjects_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.oc_calendarobjects_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: oc_calendarobjects_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.oc_calendarobjects_id_seq OWNED BY public.oc_calendarobjects.id;


--
-- Name: oc_calendars; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.oc_calendars (
    id bigint NOT NULL,
    principaluri character varying(255) DEFAULT NULL::character varying,
    displayname character varying(255) DEFAULT NULL::character varying,
    uri character varying(255) DEFAULT NULL::character varying,
    synctoken integer DEFAULT 1 NOT NULL,
    description character varying(255) DEFAULT NULL::character varying,
    calendarorder integer DEFAULT 0 NOT NULL,
    calendarcolor character varying(255) DEFAULT NULL::character varying,
    timezone text,
    components character varying(64) DEFAULT NULL::character varying,
    transparent smallint DEFAULT 0 NOT NULL,
    deleted_at integer,
    default_alarm_pday integer,
    default_alarm_fday integer
);


--
-- Name: oc_calendars_federated; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.oc_calendars_federated (
    id bigint NOT NULL,
    display_name character varying(255) NOT NULL,
    color character varying(7) DEFAULT NULL::character varying,
    uri character varying(255) NOT NULL,
    principaluri character varying(255) NOT NULL,
    remote_url character varying(255) NOT NULL,
    token character varying(255) NOT NULL,
    sync_token integer DEFAULT 0 NOT NULL,
    last_sync bigint,
    shared_by character varying(255) NOT NULL,
    shared_by_display_name character varying(255) NOT NULL,
    components character varying(255) NOT NULL,
    permissions integer NOT NULL,
    state integer DEFAULT 0 NOT NULL
);


--
-- Name: oc_calendars_federated_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.oc_calendars_federated_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: oc_calendars_federated_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.oc_calendars_federated_id_seq OWNED BY public.oc_calendars_federated.id;


--
-- Name: oc_calendars_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.oc_calendars_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: oc_calendars_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.oc_calendars_id_seq OWNED BY public.oc_calendars.id;


--
-- Name: oc_calendarsubscriptions; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.oc_calendarsubscriptions (
    id bigint NOT NULL,
    uri character varying(255) DEFAULT NULL::character varying,
    principaluri character varying(255) DEFAULT NULL::character varying,
    displayname character varying(100) DEFAULT NULL::character varying,
    refreshrate character varying(10) DEFAULT NULL::character varying,
    calendarorder integer DEFAULT 0 NOT NULL,
    calendarcolor character varying(255) DEFAULT NULL::character varying,
    striptodos smallint,
    stripalarms smallint,
    stripattachments smallint,
    lastmodified integer,
    synctoken integer DEFAULT 1 NOT NULL,
    source text
);


--
-- Name: oc_calendarsubscriptions_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.oc_calendarsubscriptions_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: oc_calendarsubscriptions_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.oc_calendarsubscriptions_id_seq OWNED BY public.oc_calendarsubscriptions.id;


--
-- Name: oc_cards; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.oc_cards (
    id bigint NOT NULL,
    addressbookid bigint DEFAULT 0 NOT NULL,
    carddata bytea,
    uri character varying(255) DEFAULT NULL::character varying,
    lastmodified bigint,
    etag character varying(32) DEFAULT NULL::character varying,
    size bigint NOT NULL,
    uid character varying(255) DEFAULT NULL::character varying
);


--
-- Name: oc_cards_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.oc_cards_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: oc_cards_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.oc_cards_id_seq OWNED BY public.oc_cards.id;


--
-- Name: oc_cards_properties; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.oc_cards_properties (
    id bigint NOT NULL,
    addressbookid bigint DEFAULT 0 NOT NULL,
    cardid bigint DEFAULT 0 NOT NULL,
    name character varying(64) DEFAULT NULL::character varying,
    value character varying(255) DEFAULT NULL::character varying,
    preferred integer DEFAULT 1 NOT NULL
);


--
-- Name: oc_cards_properties_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.oc_cards_properties_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: oc_cards_properties_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.oc_cards_properties_id_seq OWNED BY public.oc_cards_properties.id;


--
-- Name: oc_dav_absence; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.oc_dav_absence (
    id integer NOT NULL,
    user_id character varying(64) NOT NULL,
    first_day character varying(10) NOT NULL,
    last_day character varying(10) NOT NULL,
    status character varying(100) NOT NULL,
    message text NOT NULL,
    replacement_user_id character varying(64) DEFAULT ''::character varying,
    replacement_user_display_name character varying(64) DEFAULT ''::character varying
);


--
-- Name: oc_dav_absence_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.oc_dav_absence_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: oc_dav_absence_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.oc_dav_absence_id_seq OWNED BY public.oc_dav_absence.id;


--
-- Name: oc_dav_cal_proxy; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.oc_dav_cal_proxy (
    id bigint NOT NULL,
    owner_id character varying(64) NOT NULL,
    proxy_id character varying(64) NOT NULL,
    permissions integer
);


--
-- Name: oc_dav_cal_proxy_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.oc_dav_cal_proxy_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: oc_dav_cal_proxy_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.oc_dav_cal_proxy_id_seq OWNED BY public.oc_dav_cal_proxy.id;


--
-- Name: oc_dav_shares; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.oc_dav_shares (
    id bigint NOT NULL,
    principaluri character varying(255) DEFAULT NULL::character varying,
    type character varying(255) DEFAULT NULL::character varying,
    access smallint,
    resourceid bigint NOT NULL,
    publicuri character varying(255) DEFAULT NULL::character varying,
    token character varying(255) DEFAULT NULL::character varying
);


--
-- Name: oc_dav_shares_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.oc_dav_shares_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: oc_dav_shares_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.oc_dav_shares_id_seq OWNED BY public.oc_dav_shares.id;


--
-- Name: oc_group_user; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.oc_group_user (
    gid character varying(64) DEFAULT ''::character varying NOT NULL,
    uid character varying(64) DEFAULT ''::character varying NOT NULL
);


--
-- Name: oc_groups; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.oc_groups (
    gid character varying(64) DEFAULT ''::character varying NOT NULL,
    displayname character varying(255) DEFAULT 'name'::character varying NOT NULL
);


--
-- Name: oc_preferences; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.oc_preferences (
    userid character varying(64) DEFAULT ''::character varying NOT NULL,
    appid character varying(32) DEFAULT ''::character varying NOT NULL,
    configkey character varying(64) DEFAULT ''::character varying NOT NULL,
    configvalue text,
    lazy smallint DEFAULT 0 NOT NULL,
    type smallint DEFAULT 0 NOT NULL,
    flags integer DEFAULT 0 NOT NULL,
    indexed character varying(64) DEFAULT ''::character varying
);


--
-- Name: oc_properties; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.oc_properties (
    id bigint NOT NULL,
    userid character varying(64) DEFAULT ''::character varying NOT NULL,
    propertypath character varying(255) DEFAULT ''::character varying NOT NULL,
    propertyname character varying(255) DEFAULT ''::character varying NOT NULL,
    propertyvalue text NOT NULL,
    valuetype smallint DEFAULT 1
);


--
-- Name: oc_properties_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.oc_properties_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: oc_properties_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.oc_properties_id_seq OWNED BY public.oc_properties.id;


--
-- Name: oc_schedulingobjects; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.oc_schedulingobjects (
    id bigint NOT NULL,
    principaluri character varying(255) DEFAULT NULL::character varying,
    calendardata bytea,
    uri character varying(255) DEFAULT NULL::character varying,
    lastmodified integer,
    etag character varying(32) DEFAULT NULL::character varying,
    size bigint NOT NULL
);


--
-- Name: oc_schedulingobjects_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.oc_schedulingobjects_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: oc_schedulingobjects_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.oc_schedulingobjects_id_seq OWNED BY public.oc_schedulingobjects.id;


--
-- Name: oc_users; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.oc_users (
    uid character varying(64) DEFAULT ''::character varying NOT NULL,
    displayname character varying(64) DEFAULT NULL::character varying,
    password character varying(255) DEFAULT ''::character varying NOT NULL,
    uid_lower character varying(64) DEFAULT ''::character varying
);


--
-- Name: oc_addressbookchanges id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.oc_addressbookchanges ALTER COLUMN id SET DEFAULT nextval('public.oc_addressbookchanges_id_seq'::regclass);


--
-- Name: oc_addressbooks id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.oc_addressbooks ALTER COLUMN id SET DEFAULT nextval('public.oc_addressbooks_id_seq'::regclass);


--
-- Name: oc_authtoken id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.oc_authtoken ALTER COLUMN id SET DEFAULT nextval('public.oc_authtoken_id_seq'::regclass);


--
-- Name: oc_calendarchanges id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.oc_calendarchanges ALTER COLUMN id SET DEFAULT nextval('public.oc_calendarchanges_id_seq'::regclass);


--
-- Name: oc_calendarobjects id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.oc_calendarobjects ALTER COLUMN id SET DEFAULT nextval('public.oc_calendarobjects_id_seq'::regclass);


--
-- Name: oc_calendars id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.oc_calendars ALTER COLUMN id SET DEFAULT nextval('public.oc_calendars_id_seq'::regclass);


--
-- Name: oc_calendars_federated id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.oc_calendars_federated ALTER COLUMN id SET DEFAULT nextval('public.oc_calendars_federated_id_seq'::regclass);


--
-- Name: oc_calendarsubscriptions id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.oc_calendarsubscriptions ALTER COLUMN id SET DEFAULT nextval('public.oc_calendarsubscriptions_id_seq'::regclass);


--
-- Name: oc_cards id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.oc_cards ALTER COLUMN id SET DEFAULT nextval('public.oc_cards_id_seq'::regclass);


--
-- Name: oc_cards_properties id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.oc_cards_properties ALTER COLUMN id SET DEFAULT nextval('public.oc_cards_properties_id_seq'::regclass);


--
-- Name: oc_dav_absence id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.oc_dav_absence ALTER COLUMN id SET DEFAULT nextval('public.oc_dav_absence_id_seq'::regclass);


--
-- Name: oc_dav_cal_proxy id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.oc_dav_cal_proxy ALTER COLUMN id SET DEFAULT nextval('public.oc_dav_cal_proxy_id_seq'::regclass);


--
-- Name: oc_dav_shares id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.oc_dav_shares ALTER COLUMN id SET DEFAULT nextval('public.oc_dav_shares_id_seq'::regclass);


--
-- Name: oc_properties id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.oc_properties ALTER COLUMN id SET DEFAULT nextval('public.oc_properties_id_seq'::regclass);


--
-- Name: oc_schedulingobjects id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.oc_schedulingobjects ALTER COLUMN id SET DEFAULT nextval('public.oc_schedulingobjects_id_seq'::regclass);


--
-- Data for Name: oc_accounts; Type: TABLE DATA; Schema: public; Owner: -
--

INSERT INTO public.oc_accounts VALUES ('admin', '{"displayname":{"value":"admin","scope":"v2-federated","verified":"0"},"address":{"value":"","scope":"v2-local","verified":"0"},"website":{"value":"","scope":"v2-local","verified":"0"},"email":{"value":null,"scope":"v2-federated","verified":"0"},"avatar":{"scope":"v2-federated"},"phone":{"value":"","scope":"v2-local","verified":"0"},"twitter":{"value":"","scope":"v2-local","verified":"0"},"bluesky":{"value":"","scope":"v2-local","verified":"0"},"fediverse":{"value":"","scope":"v2-local","verified":"0"},"organisation":{"value":"","scope":"v2-local"},"role":{"value":"","scope":"v2-local"},"headline":{"value":"","scope":"v2-local"},"biography":{"value":"","scope":"v2-local"},"birthdate":{"value":"","scope":"v2-local"},"profile_enabled":{"value":"1"},"pronouns":{"value":"","scope":"v2-federated"}}');
INSERT INTO public.oc_accounts VALUES ('dave', '{"displayname":{"value":"Dave","scope":"v2-federated","verified":"0"},"address":{"value":"","scope":"v2-local","verified":"0"},"website":{"value":"","scope":"v2-local","verified":"0"},"email":{"value":"dave@example.org","scope":"v2-federated","verified":"1"},"avatar":{"value":"","scope":"v2-federated","verified":"0"},"phone":{"value":"","scope":"v2-local","verified":"0"},"twitter":{"value":"","scope":"v2-local","verified":"0"},"bluesky":{"value":"","scope":"v2-local","verified":"0"},"fediverse":{"value":"","scope":"v2-local","verified":"0"},"organisation":{"value":"","scope":"v2-local","verified":"0"},"role":{"value":"","scope":"v2-local","verified":"0"},"headline":{"value":"","scope":"v2-local","verified":"0"},"biography":{"value":"","scope":"v2-local","verified":"0"},"birthdate":{"value":"","scope":"v2-local","verified":"0"},"profile_enabled":{"value":"1","scope":"v2-local","verified":"0"},"pronouns":{"value":"","scope":"v2-federated","verified":"0"}}');
INSERT INTO public.oc_accounts VALUES ('alice', '{"displayname":{"value":"Alice","scope":"v2-federated","verified":"0"},"address":{"value":"","scope":"v2-local","verified":"0"},"website":{"value":"","scope":"v2-local","verified":"0"},"email":{"value":"alice@example.org","scope":"v2-federated","verified":"1"},"avatar":{"value":"","scope":"v2-federated","verified":"0"},"phone":{"value":"","scope":"v2-local","verified":"0"},"twitter":{"value":"","scope":"v2-local","verified":"0"},"bluesky":{"value":"","scope":"v2-local","verified":"0"},"fediverse":{"value":"","scope":"v2-local","verified":"0"},"organisation":{"value":"","scope":"v2-local","verified":"0"},"role":{"value":"","scope":"v2-local","verified":"0"},"headline":{"value":"","scope":"v2-local","verified":"0"},"biography":{"value":"","scope":"v2-local","verified":"0"},"birthdate":{"value":"","scope":"v2-local","verified":"0"},"profile_enabled":{"value":"1","scope":"v2-local","verified":"0"},"pronouns":{"value":"","scope":"v2-federated","verified":"0"}}');
INSERT INTO public.oc_accounts VALUES ('carol', '{"displayname":{"value":"Carol","scope":"v2-federated","verified":"0"},"address":{"value":"","scope":"v2-local","verified":"0"},"website":{"value":"","scope":"v2-local","verified":"0"},"email":{"value":"carol@example.org","scope":"v2-federated","verified":"1"},"avatar":{"value":"","scope":"v2-federated","verified":"0"},"phone":{"value":"","scope":"v2-local","verified":"0"},"twitter":{"value":"","scope":"v2-local","verified":"0"},"bluesky":{"value":"","scope":"v2-local","verified":"0"},"fediverse":{"value":"","scope":"v2-local","verified":"0"},"organisation":{"value":"","scope":"v2-local","verified":"0"},"role":{"value":"","scope":"v2-local","verified":"0"},"headline":{"value":"","scope":"v2-local","verified":"0"},"biography":{"value":"","scope":"v2-local","verified":"0"},"birthdate":{"value":"","scope":"v2-local","verified":"0"},"profile_enabled":{"value":"1","scope":"v2-local","verified":"0"},"pronouns":{"value":"","scope":"v2-federated","verified":"0"}}');
INSERT INTO public.oc_accounts VALUES ('bob', '{"displayname":{"value":"Bob","scope":"v2-federated","verified":"0"},"address":{"value":"","scope":"v2-local","verified":"0"},"website":{"value":"","scope":"v2-local","verified":"0"},"email":{"value":"bob@example.org","scope":"v2-federated","verified":"1"},"avatar":{"value":"","scope":"v2-federated","verified":"0"},"phone":{"value":"","scope":"v2-local","verified":"0"},"twitter":{"value":"","scope":"v2-local","verified":"0"},"bluesky":{"value":"","scope":"v2-local","verified":"0"},"fediverse":{"value":"","scope":"v2-local","verified":"0"},"organisation":{"value":"","scope":"v2-local","verified":"0"},"role":{"value":"","scope":"v2-local","verified":"0"},"headline":{"value":"","scope":"v2-local","verified":"0"},"biography":{"value":"","scope":"v2-local","verified":"0"},"birthdate":{"value":"","scope":"v2-local","verified":"0"},"profile_enabled":{"value":"1","scope":"v2-local","verified":"0"},"pronouns":{"value":"","scope":"v2-federated","verified":"0"}}');


--
-- Data for Name: oc_addressbookchanges; Type: TABLE DATA; Schema: public; Owner: -
--

INSERT INTO public.oc_addressbookchanges VALUES (1, 'default', 1, 2, 1, 1796914537);
INSERT INTO public.oc_addressbookchanges VALUES (2, 'default', 2, 2, 3, 1796914578);
INSERT INTO public.oc_addressbookchanges VALUES (3, 'Database:alice.vcf', 1, 1, 1, 1796914579);
INSERT INTO public.oc_addressbookchanges VALUES (4, 'Database:alice.vcf', 2, 1, 2, 1796914579);
INSERT INTO public.oc_addressbookchanges VALUES (5, 'Database:alice.vcf', 3, 1, 2, 1796914579);
INSERT INTO public.oc_addressbookchanges VALUES (6, 'Database:bob.vcf', 4, 1, 1, 1796914579);
INSERT INTO public.oc_addressbookchanges VALUES (7, 'Database:bob.vcf', 5, 1, 2, 1796914579);
INSERT INTO public.oc_addressbookchanges VALUES (8, 'Database:bob.vcf', 6, 1, 2, 1796914579);
INSERT INTO public.oc_addressbookchanges VALUES (9, 'Database:carol.vcf', 7, 1, 1, 1796914580);
INSERT INTO public.oc_addressbookchanges VALUES (10, 'Database:carol.vcf', 8, 1, 2, 1796914580);
INSERT INTO public.oc_addressbookchanges VALUES (11, 'Database:carol.vcf', 9, 1, 2, 1796914580);
INSERT INTO public.oc_addressbookchanges VALUES (12, 'Database:dave.vcf', 10, 1, 1, 1796914581);
INSERT INTO public.oc_addressbookchanges VALUES (13, 'Database:dave.vcf', 11, 1, 2, 1796914581);
INSERT INTO public.oc_addressbookchanges VALUES (14, 'Database:dave.vcf', 12, 1, 2, 1796914581);
INSERT INTO public.oc_addressbookchanges VALUES (15, 'Database:dave.vcf', 13, 1, 3, 1796914582);
INSERT INTO public.oc_addressbookchanges VALUES (16, 'card-001.vcf', 1, 3, 1, 1796914589);
INSERT INTO public.oc_addressbookchanges VALUES (17, 'card-002.vcf', 2, 3, 1, 1796914589);
INSERT INTO public.oc_addressbookchanges VALUES (18, 'card-003.vcf', 3, 3, 1, 1796914589);
INSERT INTO public.oc_addressbookchanges VALUES (19, 'card-004.vcf', 4, 3, 1, 1796914589);
INSERT INTO public.oc_addressbookchanges VALUES (20, 'card-005.vcf', 5, 3, 1, 1796914589);
INSERT INTO public.oc_addressbookchanges VALUES (21, 'card-006.vcf', 6, 3, 1, 1796914590);
INSERT INTO public.oc_addressbookchanges VALUES (22, 'card-007.vcf', 7, 3, 1, 1796914590);
INSERT INTO public.oc_addressbookchanges VALUES (23, 'card-008.vcf', 8, 3, 1, 1796914590);
INSERT INTO public.oc_addressbookchanges VALUES (24, 'card-009.vcf', 9, 3, 1, 1796914590);
INSERT INTO public.oc_addressbookchanges VALUES (25, 'card-010.vcf', 10, 3, 1, 1796914590);
INSERT INTO public.oc_addressbookchanges VALUES (26, 'card-011.vcf', 11, 3, 1, 1796914590);
INSERT INTO public.oc_addressbookchanges VALUES (27, 'card-012.vcf', 12, 3, 1, 1796914590);
INSERT INTO public.oc_addressbookchanges VALUES (28, 'card-001.vcf', 1, 6, 1, 1796914591);
INSERT INTO public.oc_addressbookchanges VALUES (29, 'card-002.vcf', 2, 6, 1, 1796914591);
INSERT INTO public.oc_addressbookchanges VALUES (30, 'card-003.vcf', 3, 6, 1, 1796914591);
INSERT INTO public.oc_addressbookchanges VALUES (31, 'card-004.vcf', 4, 6, 1, 1796914591);
INSERT INTO public.oc_addressbookchanges VALUES (32, 'card-005.vcf', 5, 6, 1, 1796914591);
INSERT INTO public.oc_addressbookchanges VALUES (33, 'card-001.vcf', 1, 4, 1, 1796914591);
INSERT INTO public.oc_addressbookchanges VALUES (34, 'card-002.vcf', 2, 4, 1, 1796914591);
INSERT INTO public.oc_addressbookchanges VALUES (35, 'card-003.vcf', 3, 4, 1, 1796914592);


--
-- Data for Name: oc_addressbooks; Type: TABLE DATA; Schema: public; Owner: -
--

INSERT INTO public.oc_addressbooks VALUES (2, 'principals/users/admin', 'Contacts', 'contacts', NULL, 3);
INSERT INTO public.oc_addressbooks VALUES (1, 'principals/system/system', 'system', 'system', 'System addressbook which holds all users of this instance', 14);
INSERT INTO public.oc_addressbooks VALUES (5, 'principals/users/carol', 'Contacts', 'contacts', NULL, 1);
INSERT INTO public.oc_addressbooks VALUES (3, 'principals/users/alice', 'Contacts', 'contacts', NULL, 13);
INSERT INTO public.oc_addressbooks VALUES (6, 'principals/users/alice', 'Friends', 'friends', NULL, 6);
INSERT INTO public.oc_addressbooks VALUES (4, 'principals/users/bob', 'Contacts', 'contacts', NULL, 4);


--
-- Data for Name: oc_authtoken; Type: TABLE DATA; Schema: public; Owner: -
--

INSERT INTO public.oc_authtoken VALUES (1, 'alice', 'alice', 'jWvCfi55Y/emqqIiwF05jIk3hBxc5l/Z2/Y1/IQQ+601RroqN+VhTgnudzmnlvRMkZZYc9OSGpeYDdCIn6BteQfwcibxNPZ4Fk6s9Q0/MBcqleHVIf5Jfxp6Vev8TelMshDweji8mMgJ8HsuFZwFW6iBKHdgS2oFFPSU42Te0KikZ9QjelvpKSfZmD//R/SQHAMR6HqxyrMETOjmHMUDDcfnpdJmStvGgyjUhP8uvTIwnN350/9x/2OTWMICHLPyx15sXjGSWPKO+u7vz5HXrm4VYSNUdmL+PCNDRhJKAjRkjynSs+uV5OKALfuHxSsPqAqPavMB2tyzR3yJHePDRA==', 'Phone One', '835738b8e995da405f0281ed6ca5bd044cf7c4e792655e504c5177e76137bce6490cbb0fb1f3e8c3f349dc2734dae6e0c41e36a731aa055e03162a125144ce32', 1, 0, 1796914592, 1796914592, NULL, NULL, 'dc09840b4a46b502977277755a4b6b4a529953244e8b400b07bdb2bdc41af5b5050e38e60ef3b1b23093fdd0f8f97653b120d36e9b3f29648f6ae614d45d49fa63ec467a189fa13da03cada18609f97ddaa3c7cff887593f67870eb9e42113829cc20ebf9b42d91eb9a6dd988657c2a3feaf770cfb91f4569cc8c003679398d62495f9d51fffa8e97b2f1c28bb24ac060d9469f7af50aa43c0218c716e0aeacb04c13a00cb2bc10df0064b7344e2f017227564430df7346d1647c338d6b616d5f3c2d538f00281f61414cc43d96730919079d01af9eacb2f1054c9e9464808ef2e8d5a4b1cff2c86651cea78c649585774b4a0fae59f33878a0781df7e23ead310ef142830689fa8f14a2c6cc8e80fc378a1c9fa7cf90a1e9d574e84fdc86109665bff64e2871b18af956c8971e7f40d8a50c012ba91acb164d7ae5efae94e58c2b9ca1529d931ae8c53f62432364dba9642a5a7b6eb9e7f934167751ce093ebaaa28c9ece96ba2818918d6a2c0f38ed9a5a97761526a4b2e2446455ac316fc937ed9b04c6069323659104f5f6ba6ae82d8749c84bdcc2416dd5fd1a3b1bda85dfa6df7403658f200271894072adfeb3af1db7b6d2fa86aecbcec3f935f6bf478204f627ee91647bb5616245d17e7e6a9dee8781b1f82ce36587869de6200bf23b9ebfbd1653461ec3ec38c24da3db838e9995843f572adb85363cb7a823388fedd3d234062cba5b6a8338fb893ef99e0025f6f88dbc3d708ab38046cdd42596d14829b33bed9b6289f6636e600f3fb8d884bd5a1f40c399ba116e5b909e3ef81c12a7fee7c0decf2f365120be01329b8eb0d09d2fa5e8dd88e24dd88e232344174407b429d42653dc3e330200f3b614c3413d7a214c0735050eefc1cd3d82d95d2d3fb3d648f59ec3455f060afa52426565fe182cf491f37d958d5d4b11a03fb66f03c003264957e9b75342e6d9422a35f56abc7c71031b9f51ca2d93481e29ed704a425d11797f17501fd697435b93348d6bca32d7fb0bc3fa5514eb86cd93c328d97a94989b3ea0d644e45aaf2cf6be0d3b623ace6e273f289ebd6c8993580fdd263218ced379f42faabff3e49f4f50fdc5c002173e947eda7449246779a52c8649f735ba887b79fe8d1ef29c34d50c257f3e60a4cdb12d945c7b27b99de58d915035d2d5ad84e954a013bc8ac6a8c9f763e4e518c08b60c90d3c6e431deb07eaa9ea6459b39b03a70ca09aa2303e3b8be380cf1154cef8f84fc0c644e557c54023daeb5b9e5850568d348e46177ad20b82e1aaee522e315400cc04332f0996d2762c188dea1b1ed6042690bdb6dfd867d9ab2ef8f082ab508125838156d2ee5a8a7923c7fc80273feb8445b11699ccf11ca394bc0ebc571447a650351cff30b905677b12b90105c7aea6f04380c7ae89bf8a54c2efe092f8d8bc608b64c7d2e1714d6379a7c97e2fcf06cb1cf8047d16667d1328db8cca63da20074fded33060e197c2f2c8ce1f3f6f7d739643fff2d22290755887970d856e6dfbfdf7f44bbd42a3c12531395b4eb7b15f6b789e9177b3b51f94b24d48d188cce515e1c2a3340432fca62ab952dd59b3098ed8447b4dfc2bfdb18aa4aa6b88aa888d2e8aba4938b3d6535a3c3f4f5ce237660cee7751cdd969eb56f8dede3af3fefef8558441ae8784cc0c632d42f3b73d14a3da2b0dc9d97733f1cdb9af0efc604b5294af955cca791c75a8ad3b4381a31a28e281f2ea8132a0886551ad6848a2d4f09082516cfa66806b9ba41512805c176d89839b2806fe6096648c31540ffbd1567f00e01ce5afca1bb18c5188119667acdb66d3229a3bfe6e43fcadba9186be78ed0bc05aec775a96745a33c44113c8c3e93bf572e5b122ac4a0f45853e337390f40915e5d916d3e714b022d893a480e4161c67d98ff7734c8b87b906a1b43402cb2ac6deb5b716c009d28e7b2b23aad5914380290b6741ec0bf073d010733a37a4aaf010567d3d15b276a12be4b03d41cb180d356b4a2ff9e8585058b5a75f9bceafabf26ea4683f82abad63dd1aab91471fcfb2ef28bf540d559e323d074ba5b9376cdb2f738fbce7c2d67ff2c0a3ca0f94405e4d6be8ab6344467f9b51a5081b0b7272f85ef90b2ee29e2fac8e554b0a5fd6ce60055cb941e0bc67ee62e84520229b3a71b04511438cf9a184753338a7da376023876577d7d6472d7f5078291cd5d9bb1ae08e695f5762eb593faa78d2286ee8179f244be28fe2dbebbc5b963f08029b948869ebe866984c741cd0386d4d2caa41a9e2c23d13a655513abd77f01f7470fcc9e9db4b776f4339018078bec893f3b010f4d5563da06248c1be20c403a441c4798529e5b98867a774095e906466373551e1974e873200464a3b8d6b2b37dfd3bf599c5df461dd9a9b2b1e80|9db6c216eaf7dfbbc8c83c3be6f9087b|ae9dcf7bfca4f445f3aac42bcdefdc2f1e621250dfa23460b1bb315d49467031ad68e0077de04c85bf617d8d1d0f9c3d4b05cf4a941bb8e8b421c946cfd6e0ab|3', '-----BEGIN PUBLIC KEY-----
MIIBIjANBgkqhkiG9w0BAQEFAAOCAQ8AMIIBCgKCAQEAyf0J/zIOyZBRhdQnHEpq
FCKjO5UURBVk7W6vqf/i23iUz0KFnWFRmTd0ApXRAr/3uvVDwZ1oG+oD6W5wWcpp
J7oaLxm/KRXZubKanQdJZqmgs/fscQnw8I7yIiIsVW6Pv1q+YmKs/kqDRbiodsfH
h57z07cpKWpnT5R9yNAsfCDpDS+FSt6gWx22dl9aUOjGUBL4txGLXPxt/tTINEkA
IIBo/0lss035Jn/yeDSQSYimn+fWYfT+mMSVEWIu3ABOA6FMEGXX2ChWkfyHiV3n
xiFFJbrsedNbWlWf4wQ4iTtDHvQf5lL2rbKg21Iro3RqqYazdFq+D8HUkkJT4rpL
RwIDAQAB
-----END PUBLIC KEY-----
', 2, false, '3|$argon2id$v=19$m=65536,t=4,p=1$YXJVbWV1OHcxdVVwdW0ycw$fPPvS2AChcbRMTpXKBJTyNhVGBPszYykpHE7vQWXxH0');
INSERT INTO public.oc_authtoken VALUES (2, 'alice', 'alice', 'l6i/zHPGorVBNMkQT7T8OnnBQMvvKvAi/cV4mK2QM3DBq5bXylRmbCSmqd0cL0TuJ7sRQMcTU6B8zxApYGbe+pO4ttdWdYGF48evHexd8xPRSyJjOIzx0V7OyE9hy+EP6cSEc0tBxNWVYVPYQhYsrOQsRTrwef3jFN63Ai14uo/gC12Ob9cwkvVPnMvGBUU4TZvW4Qffr90Fyt4aT6Fz04y/zjWLS9G0CsoTUhLYKbf1NzqTv8/A5VnoOIan/1nX2rSd7WWwGO3zK2/AsMmZji9Z1neH5wHa/xqP93tfXP7IjbmawIiN3Bk6sGQ27OE1Ydi4iFbUFka+nIri9dCUYw==', 'DAVx5 on Pixel', '00e4a656cb766a92aaaff8b8918e97ea3705223b469b2eb6925aae7a047af73baa7af6a0a0b34a6fa10ebf6a8745049fdece6ae576008c05945ffb46cb964284', 1, 0, 1796914592, 1796914592, NULL, NULL, 'ff573a97732f3ba1bc83f9e4cb0a73cebe102f9525d4e8e99c2c820677135589180cf42f98eb16205eb52001bce89b1c4da867368d6124857303109b539296b72cd2955082418b83272388d4d1e238d82b60ddb1a74d4eff92c81884ee283fe02deab79ce4b08faada100ef19fe172f5689ba008373c8418742a0b61a1b97924212ed044796b53d9138304bd934837216610214689baf531eec31b82da13e296220f3178336707101b5c0c1d1e033079bf44652cdb0836113fed18419f5f6f6a66629b2d44755b313bad8718bf02c5d502a7401b7335b6081ea15bf8d8badd056b3d7e793a47aa96548f47b87787922435eec2f0879ec29983e35cca4e83f8729a4a0bac85843f5bafa25ee35ad7edea483bd4940d72dc7802978206a7367d676d0aab82ba3eb8ef1bf7952c7cebd7f81743b61966dad3e0a7b2ef68c873ba0165ca5870d2a96845d7531cd59ab57119c48b4c28385271b73cd0137b2ca1f6bd0370c34b44d78e35e90fa33a6a448963885ea1836441cabab76b3ce2951b8aa2ddd3daa97d7690b59f7060153abec16a42d44814bf0ce0ab6232da13243bf626c32f695350c9430d674950fc0d3d96461889b270323d61056ab4b4013dc44d2388a961967564f3984bd727d8a2cd3ba74bf3a4b6698fd69b18019e872db70279b22be7524e62a215e71872b8cc0309ff89736a9de5c8c8a4d0b370ae349dcaadc4109521757dcbd19b65160fa4fccea36e6786e5390e7e4700878b91228d196667b5cd47a4e413e099d8587edea2ff4fd9c986431fc777bca080b40e8198521d2334586aae45734d9d5a47f291834b9f9218b1e09cbd3b65074f2d5ab2d00bb41264f496a1b36520060cf56c4815b8669f64544bd9bf1f32951dcb2be163218cfdcdeb4ee46ce4542881c1d50e8ccc49e094ac6a4e4899e5db4c5c243116d63561500c6a0ec4d3cc0fbff19991343be4f16d497795afb4885538c9f8d8515caa71080ba6ce34714f753ffa182b49173d7f99c81844b0e80f2df00fdf5c0deea0ec323189f379e05a61cec90dc5752be0f3e0b66679110538aeb0541685694d070004563050b8482bf29c16cd86a41386f147afe798c16ebffde9584e3b7e867721a1d5288d8b9f50d7e939bbcdcee0d361818e54d17d32b8ba9df433b29b0488168c4d0006956e218aa0eb9c9c0a1838c320bdae24e96a87ec2f3e78ba1777ce07d88300d9b8ffd54c1c794cb32cca40e94d8a8637e09097c5e910225d37b9ebb7cea24ae39ae6616aa915e6b26116ddf2784992bfb6cf82e8af72acc27529c7caf1405d68df824c1e74561e221c41e12e5ca9a178556c71cdf9119c619855c4b6ce731fdaaf9987b8c1a768deea7771bbdc15c2d57e0d86ef37e468d7a2a88f2377874f3701969699f4eb884120471c7916924667bebca77e7d8a9a530c654fb277c738003c946590053db516bdc3565a0f23fff559fdda33cdac1881f4f5b8b2d835ab7fdd92926b46dce14c1192d1bca10c0e617352a8a9cd925a815d1861b3a2a14d0194a7c867f0dd7c06118a02e3301e23c37b6604767cb15ba818804d48ee6d3f346c12b53f86f3faaa5380f4a2f84fbd66cf975700888c1e7e14f22a3342ba23711ecb2ac887b1c84850c0416b79e597c1a17a88c8655d93fce545e84fa20af5d19fd449d3fd4eddd4a5d1c492eb5c2b50fa876759366a2b3006126619d3c2b669235825af4b86ca34f25f1281f497bcc65cbc9fd2cd0768367051d3518b833b92b82119373e924ed12da9e693dcbb606393dfb141edb8ce99f37f0c5f71249f70354a88c24d49c682e2285661a43d64ec6f33e6d8a2aae904026242743f0a98b7f50e5d495b3db59e628daba605cbea49a5bc1c14f2b2c32d2123b458e8fcbf8d977c143641d9b6e348dfb8d7dae518e431e4c4da0dba7ccd0412d407e6f3e3b06c9659e673a51e2c225bc2304ff3e471109dabbb5b48e5ea955ee769ba1168b12453c985b939fafe325035b23e26c1b829cfa36585ef4b20cb5ebe83c3d8e445cb71ae4a6e861fa8b979106e60a3a5c7bc09277bc57b36f8c420b794e13b6dccae320f4387d43dc5eddfd124deca95379dd472ee2fc3cdaec4ea5410dcb8973ee1c8353fad9b03d583db5b27d525196043f70f5538aa488f5844edfa9b053863488e9164983de305997670e75797683f73f67f1cb4008762e35ab28069e8f39253ba15acc5d4130b9598e281df46ff32a6b23d90497cd4984d67be4638dad40ffd0e386a1ba4ce71059f8a54ad5fd3a04ef5d0a7b17caaa8a1db78e4c115cd4fa3bff375d57cf07743cf3946dd0eb0332ae29dff030de88a5c4f47021c77b5f7980311cb59ddf32621ffb42ed8eda53ee7257feab465e608c1a5a6433277846dc026bc84f043eb49e302d3|19584f8a4c631809d05de6a37ec7205d|bdd7a8e415688aaa3d6c771d94284e7f3c9c9505dd250654605e255353db18af92fec3a260fa2974bbc0b78c1a46a53493aad928c0dc83886cc3bf243497fce1|3', '-----BEGIN PUBLIC KEY-----
MIIBIjANBgkqhkiG9w0BAQEFAAOCAQ8AMIIBCgKCAQEAt2hs4X4Qqhoda+VI+7MW
zFiMFb02qXC4bC7bb57WLyrw1zM95RjdPm/NPH7H1ZeSGGpZYrS8iYdqlipp525/
nBmslkrevA3F85D6al9fqPPsLFBjjr87zLmWP19dqWwlwWQF2TUGVJQKBLC3wVkR
DctW4o5YaXo4gzPsCvd6cgFZqZS6zPALpPQVSm8vjk4RqFnVYJjYMIA97KBYtllI
bCjo+7l/4N7CZSxkTU4IKJZkmN2qVzCvC6utIBYSWlO61MvmARJV+IHov0H3qhqK
h1wOBDQK7QVRk4lRTBk59cqTtisgtXvqxqCrG69j6PECjmCOqzvVPM8s0N9Ng4qR
ZwIDAQAB
-----END PUBLIC KEY-----
', 2, false, '3|$argon2id$v=19$m=65536,t=4,p=1$YXJVbWV1OHcxdVVwdW0ycw$fPPvS2AChcbRMTpXKBJTyNhVGBPszYykpHE7vQWXxH0');
INSERT INTO public.oc_authtoken VALUES (3, 'bob', 'bob', 'HWWfSPfwdFjV76PBummnDaE7REpb0saRWGQ1saUOqsvjCyZ88LiXIiwzI99lIiSac0GAKeL0cakVaGocQ/0LQrUkUrhdJojx3oefNAY4yH/r4gE231KynEPBbQiG97PEgfrQPIx0wWnOmf2rumZUqPZSwVYeUNxSGJbXAa8Q1SWP4Gw+o/6iD7FPKnOo92ytZrYAJFyIyHimDKHctJ7T/6koWu9xA1cCP6S0dM3iVHDzG9hFZJ6eE3PSrs4mDRD4fiP/bzdM4u8qxynKa1h2GSN9ei5nQ2cHefHY51a6aqlxQrbm/JPyzASK/AFjq4uE4Fl0KAdVlYbE7fVZUyNsvw==', 'Thunderbird', 'f34d54dabaffcbe7a935689b78b5a336220a408ceb85a2209256d42568d4e5c6bdbf71935acc1109d2ca6f11b79509dd16285d84c6c8c6dc7e1ebd9331a8a164', 1, 0, 1796914593, 1796914593, NULL, NULL, 'bb56e778d83d36e37d0395960b3de47fcecae6223911c05fb7d98bc2dfa16174ed68c6d3865578a9d4b7b0e4a9c22727b87d8deb60bfb0019424a62be0900b4de7292dcb433bcefcf67bac728babbbf72c078687a2c76acb73e5081973c5f58f3351bd0fb0b3407a09bc2d1efe740f68a1e68f7799a2d128b9215e0b10a5a7b03c5168e3dfb1b9cc84a256a1650b9022739288544b4f662b22b622f4cd2c5032b478798ad13dbc4d5854ff818969d6fb5b5b5ee308ba24877e92df40045b4a81d32ca544ada6e3957f9813b7de93eb5e8bd4bd1437d8b103199f28f48bb4b6209efff887daafdfc8b829c714af2bdcee6c6cd3c05aa979eca5a0813fffdb598be6886d083c0531e9a058c3c986b95fb94142efb98b52427c6f30660a3d6fd64af51aad9a6fec9b72749409e65b285d06549c5290ed593b80a7312df0e08992497021be98083265c95739938848afce1b5f5f4240a69f8c0a452bc318d86ad98ffc6cff3177da0ecb30ccf567ce44dd5a43a50d3997eafe74efe207fe51eb6d5f2c12fc26a57b014e957bfd1422f3949c8bfabf9a7ae3543a6f20de3aa72cbf73c553bed569b873dbc54e2daa4f18832c8704c2bc34c69a1b2a817f839901a3ce2e364c1c2e63f2dc082e7f2912598f8556c6e54af05de17571a22fcfef32cd45558361b0c792fc5b29faf6d4f14744ce973bad0fe1f68c61c9f78c59fb74f4ec5f55e45016860e75a33154ea80bf75a22fb0957f10e782d5c5baf1ad6e75b8f43e8b5540245c842c2eacbef2975d3e9737445bd1498d752a61eff7388f77521a9753437395037a5d785b392218524a397b9280d97ddd9ea29c6195fe620c4fd1601065fc62000491f77d2a1d47a87529081af2cf9b56947b488bf0383b2b388352bb6e5f2822c43f491fc0337770294d73d8ca86eee922cf2c39838531564e67abfe6370a1391e0d019ba2769e192df4ef7ed4f837e960b57e9c2e0d42363d7bd4f10f55aacd4d0845da36b4ed45708241cb53802b2936c72741e2761766b1328fc42efe03a8ee625e77f1b729c1f4387bd2aa4bcecb332b1287efebbaf113b6fbe990c4433d40514146b3f3956b0890d3059092f252379dbcc196cfc65b66375b36ee60969f4b39762c9ea784a6e833760e5b368b2256dc7b830aa3f8e0d08b0a46c43eda9dd165997a34d644c84662c55cb4c1c11498e7fc776e771cc0e66790aaccd9cc439b219d2761be20aff7a2112a6bb536e1ef006a406af74bc37913e654343da30eaae2af841205d28aa8a29d1ebb5a2d916fe974a62281d540e7b5b24b8b88e5aef851be4466edbaa2dedd8515496e11cc46ab6f9c41422a7e2b9dccc5d5a6b25d8ae9f8ebb585344fa651959a407b0565283694d22739e99d018731b4c01604bcc22ff3ce46b2c86a66be888d6828470fc2677ae6113658df8f4405c4fbda3e198f99fc150ad6c30c770b183baaaa6808d627f549dae2ebe08ba398aa336e46e9b4eb8d245c84f4c563fe6a4f660de3a3e9dc4b7a4c87f8e228b4838c293d8ae874d593c3f651ac342d464cfa7d405d11c5902f4b315c5405bd66c3a83e0a6ff15506c3e47125828fd39d998bda881c7d3cdda6d39d88627fa3b696e019450a23c349f6d9229693f3f6c2c9fced1c5c7023e3dbbef7a7f29e619810ad330b67a140c04d969d50f73772b7924999bfc11db11dbfc17c10504dafc58bb98624e3509feaa28ddb9b5efd97561f82dde718911fd28647581128ea851b86f07139f0d033e0ba551587eb6f845180fab495765c7ca7a7e0ec78436c2e479ebb7fdad6eed813c7e90ee7449bdad12d6de8ae5c16110eceb9b10dda88a6bd16c5673900e3bb06c165096b035e17a625173bf83ea32806da2b31bd311c76ee8b82bb26afd578e1da69bdba7aedfd2ff5a662c631e141aada118bd2a223d46ad3acd654825657e3b9cfeed30263467c4690a58fa63399e565ea0793a4ddb9b93cc750cb15a76f56f70e4443881a5f87d60e90ca02495a4fcafa002d139d12a1b8f2987fc7563e847ffc7cc52839fa96fbc85d1a90d6ff1fc7a33265b3aea6da1be8d4681b7b55895aaf58c44cf403f76ccaa3baf6149cbae0b1b247b24c55f8234e4986b90931df85b159ed2f09988b930a45f607cfc8d7b25d19a7b277027532355c5b7b5701765185dba74b718a6b76064d5697f2a89d07254f180799aee4359210aff77ccc95b05886bf32dac7a6dce817d56422dba72846f480f46befae287e55be228b2e4c577533d3531429d0506d1ba0767028cb6095712e19ad917ffb9e1213673258c684f1e12aef7ae05472cf771bd5cb433952e1da77ecdc15ea5bdea16f5a2623c08a49bdccabab7d26dfc0c823f5fc93ec7d2304f5be6b2c41198367a284d02cbd11cd5de21aa1f31a|b9908612286f2caa670593e9d2304962|a4d537d86091fc3755291d8a00bad9b4f84690a374cb2f26ace4ee1600180e7855e16fe3c34f1173fee7ffb5392c05302d26714534d58e409517e77f4232f492|3', '-----BEGIN PUBLIC KEY-----
MIIBIjANBgkqhkiG9w0BAQEFAAOCAQ8AMIIBCgKCAQEAmyMbm8xf7MoXEfGQxcik
eWb3j/60AnRrcyK+2Qn88ew7D0rxlio2ZeBYmG8FJjMOqgTVJuTSjtCaUqxkY+c1
UbhXtI8dLe3tEp1XaIoSDpuQsWPmBy9E8dmUqxde+UInS3mclLxdf6TnIpqaJ2lR
vOgQV3AsmLEvQvA/17n1NoFFI5VU4xnQNLzJ0GnsGL772Jumj8JApLxRSZ9My9D0
qsPIoLBGPuh0GF40fnH9f/a/bgOCZzKN4eg4j0uC5FwLMXcrcKbJrtt8PZ4GgEQ3
W+i4pcBhdtLc77EFVHJHCEcEfh+Vdkr0J6PcrlkJzRmElM7jXVKLGBI8uSluOBsi
2wIDAQAB
-----END PUBLIC KEY-----
', 2, false, '3|$argon2id$v=19$m=65536,t=4,p=1$b21zb3BEQmRoem9DQ0FubQ$SvorPtoFxM9aKb5EaPxRvqY05tDO1I1/xNTaGgvKbmU');


--
-- Data for Name: oc_calendarchanges; Type: TABLE DATA; Schema: public; Owner: -
--

INSERT INTO public.oc_calendarchanges VALUES (1, 'd65xQ6YXbgh71JS2ykqQXs6z0Yn6uLuT.ics', 1, 1, 1, 0, 1796914537);
INSERT INTO public.oc_calendarchanges VALUES (2, 'contacts-default.ics', 1, 2, 1, 0, 1796914537);
INSERT INTO public.oc_calendarchanges VALUES (3, 'contacts-default.ics', 2, 2, 3, 0, 1796914578);
INSERT INTO public.oc_calendarchanges VALUES (4, 'o5DxIbXM1V0Dp6UCT5PPKoCXQg5F4WuS.ics', 1, 4, 1, 0, 1796914582);
INSERT INTO public.oc_calendarchanges VALUES (5, 'j1GPsDxzZrampQTFNq9hCKkDit8Jppc1.ics', 1, 8, 1, 0, 1796914584);
INSERT INTO public.oc_calendarchanges VALUES (6, 'standup.ics', 2, 4, 1, 0, 1796914585);
INSERT INTO public.oc_calendarchanges VALUES (7, 'holiday.ics', 3, 4, 1, 0, 1796914585);
INSERT INTO public.oc_calendarchanges VALUES (8, 'dentist.ics', 4, 4, 1, 0, 1796914585);
INSERT INTO public.oc_calendarchanges VALUES (9, 'besprechung.ics', 5, 4, 1, 0, 1796914585);
INSERT INTO public.oc_calendarchanges VALUES (10, 'buy-milk.ics', 1, 5, 1, 0, 1796914585);
INSERT INTO public.oc_calendarchanges VALUES (11, 'planning-1.ics', 1, 6, 1, 0, 1796914585);
INSERT INTO public.oc_calendarchanges VALUES (12, 'planning-2.ics', 2, 6, 1, 0, 1796914586);
INSERT INTO public.oc_calendarchanges VALUES (13, 'planning-3.ics', 3, 6, 1, 0, 1796914586);
INSERT INTO public.oc_calendarchanges VALUES (14, 'old-1.ics', 1, 7, 1, 0, 1796914586);
INSERT INTO public.oc_calendarchanges VALUES (15, 'old-2.ics', 2, 7, 1, 0, 1796914586);
INSERT INTO public.oc_calendarchanges VALUES (16, 'kickoff-1.ics', 1, 9, 1, 0, 1796914586);
INSERT INTO public.oc_calendarchanges VALUES (17, 'kickoff-2.ics', 2, 9, 1, 0, 1796914586);
INSERT INTO public.oc_calendarchanges VALUES (18, 'cancelled.ics', 6, 4, 1, 0, 1796914586);
INSERT INTO public.oc_calendarchanges VALUES (19, 'cancelled.ics', 7, 4, 3, 0, 1796914587);
INSERT INTO public.oc_calendarchanges VALUES (20, 'scratch-1.ics', 1, 10, 1, 0, 1796914587);
INSERT INTO public.oc_calendarchanges VALUES (21, 'Ih8TEZgPfODfp41mcnRCBbo74pUBVFKQ.ics', 1, 11, 1, 0, 1796914587);
INSERT INTO public.oc_calendarchanges VALUES (22, 'contacts-card-004.vcf.ics', 1, 12, 1, 0, 1796914589);
INSERT INTO public.oc_calendarchanges VALUES (23, 'contacts-card-008.vcf.ics', 2, 12, 1, 0, 1796914590);
INSERT INTO public.oc_calendarchanges VALUES (24, 'contacts-card-012.vcf.ics', 3, 12, 1, 0, 1796914590);
INSERT INTO public.oc_calendarchanges VALUES (25, 'friends-card-004.vcf.ics', 4, 12, 1, 0, 1796914591);


--
-- Data for Name: oc_calendarobjects; Type: TABLE DATA; Schema: public; Owner: -
--

INSERT INTO public.oc_calendarobjects VALUES (1, '\x424547494e3a5643414c454e4441520d0a56455253494f4e3a322e300d0a50524f4449443a2d2f2f53616272652f2f536162726520564f626a65637420342e352e362f2f454e0d0a43414c5343414c453a475245474f5249414e0d0a424547494e3a564556454e540d0a5549443a643635785136595862676837314a5332796b71515873367a30596e36754c75540d0a44545354414d503a3230323631323130543134353533375a0d0a53554d4d4152593a4578616d706c65206576656e74202d206f70656e206d65210d0a445453544152543a3230323631323137543130303030305a0d0a4454454e443a3230323631323137543131303030305a0d0a4445534352495054494f4e3a57656c636f6d6520746f204e657874636c6f75642043616c656e646172215c6e5c6e5468697320697320612073616d706c65206576656e74202d206578706c0d0a206f72652074686520666c65786962696c697479206f6620706c616e6e696e672077697468204e657874636c6f75642043616c656e646172206279206d616b696e6720616e7920656469740d0a207320796f752077616e74215c6e5c6e57697468204e657874636c6f75642043616c656e6461725c2c20796f752063616e3a5c6e2d204372656174655c2c20656469745c2c20616e64206d0d0a20616e616765206576656e7473206566666f72746c6573736c792e5c6e2d20437265617465206d756c7469706c652063616c656e6461727320616e64207368617265207468656d207769740d0a2068207465616d6d617465735c2c20667269656e64735c2c206f722066616d696c792e5c6e2d20436865636b20617661696c6162696c69747920616e6420646973706c617920796f7572200d0a20627573792074696d657320746f206f74686572732e5c6e2d205365616d6c6573736c7920696e746567726174652077697468206170707320616e642064657669636573207669612043610d0a206c4441562e5c6e2d20437573746f6d697a6520796f757220657870657269656e63653a207363686564756c6520726563757272696e67206576656e74735c2c2061646a757374206e6f740d0a20696669636174696f6e7320616e64206f746865722073657474696e67732e0d0a454e443a564556454e540d0a454e443a5643414c454e4441520d0a', 'd65xQ6YXbgh71JS2ykqQXs6z0Yn6uLuT.ics', 1, 1796914537, '79fc141cfe19dd9020b89a5e2c91cf6b', 853, 'VEVENT', 1797501600, 1797505200, 'd65xQ6YXbgh71JS2ykqQXs6z0Yn6uLuT', 0, 0, NULL);
INSERT INTO public.oc_calendarobjects VALUES (3, '\x424547494e3a5643414c454e4441520d0a56455253494f4e3a322e300d0a50524f4449443a2d2f2f53616272652f2f536162726520564f626a65637420342e352e362f2f454e0d0a43414c5343414c453a475245474f5249414e0d0a424547494e3a564556454e540d0a5549443a6f3544784962584d3156304470365543543550504b6f435851673546345775530d0a44545354414d503a3230323631323130543134353632325a0d0a53554d4d4152593a4578616d706c65206576656e74202d206f70656e206d65210d0a445453544152543a3230323631323137543130303030305a0d0a4454454e443a3230323631323137543131303030305a0d0a4445534352495054494f4e3a57656c636f6d6520746f204e657874636c6f75642043616c656e646172215c6e5c6e5468697320697320612073616d706c65206576656e74202d206578706c0d0a206f72652074686520666c65786962696c697479206f6620706c616e6e696e672077697468204e657874636c6f75642043616c656e646172206279206d616b696e6720616e7920656469740d0a207320796f752077616e74215c6e5c6e57697468204e657874636c6f75642043616c656e6461725c2c20796f752063616e3a5c6e2d204372656174655c2c20656469745c2c20616e64206d0d0a20616e616765206576656e7473206566666f72746c6573736c792e5c6e2d20437265617465206d756c7469706c652063616c656e6461727320616e64207368617265207468656d207769740d0a2068207465616d6d617465735c2c20667269656e64735c2c206f722066616d696c792e5c6e2d20436865636b20617661696c6162696c69747920616e6420646973706c617920796f7572200d0a20627573792074696d657320746f206f74686572732e5c6e2d205365616d6c6573736c7920696e746567726174652077697468206170707320616e642064657669636573207669612043610d0a206c4441562e5c6e2d20437573746f6d697a6520796f757220657870657269656e63653a207363686564756c6520726563757272696e67206576656e74735c2c2061646a757374206e6f740d0a20696669636174696f6e7320616e64206f746865722073657474696e67732e0d0a454e443a564556454e540d0a454e443a5643414c454e4441520d0a', 'o5DxIbXM1V0Dp6UCT5PPKoCXQg5F4WuS.ics', 4, 1796914582, 'e6e6341bb9ef4581eef9f565eec1d12e', 853, 'VEVENT', 1797501600, 1797505200, 'o5DxIbXM1V0Dp6UCT5PPKoCXQg5F4WuS', 0, 0, NULL);
INSERT INTO public.oc_calendarobjects VALUES (4, '\x424547494e3a5643414c454e4441520d0a56455253494f4e3a322e300d0a50524f4449443a2d2f2f53616272652f2f536162726520564f626a65637420342e352e362f2f454e0d0a43414c5343414c453a475245474f5249414e0d0a424547494e3a564556454e540d0a5549443a6a3147507344787a5a72616d705154464e713968434b6b446974384a707063310d0a44545354414d503a3230323631323130543134353632345a0d0a53554d4d4152593a4578616d706c65206576656e74202d206f70656e206d65210d0a445453544152543a3230323631323137543130303030305a0d0a4454454e443a3230323631323137543131303030305a0d0a4445534352495054494f4e3a57656c636f6d6520746f204e657874636c6f75642043616c656e646172215c6e5c6e5468697320697320612073616d706c65206576656e74202d206578706c0d0a206f72652074686520666c65786962696c697479206f6620706c616e6e696e672077697468204e657874636c6f75642043616c656e646172206279206d616b696e6720616e7920656469740d0a207320796f752077616e74215c6e5c6e57697468204e657874636c6f75642043616c656e6461725c2c20796f752063616e3a5c6e2d204372656174655c2c20656469745c2c20616e64206d0d0a20616e616765206576656e7473206566666f72746c6573736c792e5c6e2d20437265617465206d756c7469706c652063616c656e6461727320616e64207368617265207468656d207769740d0a2068207465616d6d617465735c2c20667269656e64735c2c206f722066616d696c792e5c6e2d20436865636b20617661696c6162696c69747920616e6420646973706c617920796f7572200d0a20627573792074696d657320746f206f74686572732e5c6e2d205365616d6c6573736c7920696e746567726174652077697468206170707320616e642064657669636573207669612043610d0a206c4441562e5c6e2d20437573746f6d697a6520796f757220657870657269656e63653a207363686564756c6520726563757272696e67206576656e74735c2c2061646a757374206e6f740d0a20696669636174696f6e7320616e64206f746865722073657474696e67732e0d0a454e443a564556454e540d0a454e443a5643414c454e4441520d0a', 'j1GPsDxzZrampQTFNq9hCKkDit8Jppc1.ics', 8, 1796914584, '607e93a31cdce100aa7b71ff06be2ca0', 853, 'VEVENT', 1797501600, 1797505200, 'j1GPsDxzZrampQTFNq9hCKkDit8Jppc1', 0, 0, NULL);
INSERT INTO public.oc_calendarobjects VALUES (5, '\x424547494e3a5643414c454e4441520d0a56455253494f4e3a322e300d0a50524f4449443a2d2f2f6e657874636c6f756420666978747572652f2f454e0d0a424547494e3a564556454e540d0a5549443a7374616e6475700d0a44545354414d503a3230323630313031543030303030305a0d0a53554d4d4152593a5374616e6475700d0a445453544152543a3230323630333032543038303030305a0d0a4454454e443a3230323630333032543038333030305a0d0a5252554c453a465245513d5745454b4c593b434f554e543d360d0a4558444154453a3230323630333039543038303030305a0d0a454e443a564556454e540d0a454e443a5643414c454e4441520d0a', 'standup.ics', 4, 1796914585, '51b4333b3e8836da14da904588d8b086', 262, 'VEVENT', 1772438400, 1775464200, 'standup', 0, 0, NULL);
INSERT INTO public.oc_calendarobjects VALUES (6, '\x424547494e3a5643414c454e4441520d0a56455253494f4e3a322e300d0a50524f4449443a2d2f2f6e657874636c6f756420666978747572652f2f454e0d0a424547494e3a564556454e540d0a5549443a686f6c696461790d0a44545354414d503a3230323630313031543030303030305a0d0a53554d4d4152593a53756d6d657220686f6c696461790d0a445453544152543b56414c55453d444154453a32303236303830310d0a4454454e443b56414c55453d444154453a32303236303831350d0a5452414e53503a5452414e53504152454e540d0a454e443a564556454e540d0a454e443a5643414c454e4441520d0a', 'holiday.ics', 4, 1796914585, '4689a5b7309028e7a8cc480a47b3fbd5', 243, 'VEVENT', 1785542400, 1786752000, 'holiday', 0, 0, NULL);
INSERT INTO public.oc_calendarobjects VALUES (7, '\x424547494e3a5643414c454e4441520d0a56455253494f4e3a322e300d0a50524f4449443a2d2f2f6e657874636c6f756420666978747572652f2f454e0d0a424547494e3a564556454e540d0a5549443a64656e746973740d0a44545354414d503a3230323630313031543030303030305a0d0a53554d4d4152593a44656e746973740d0a445453544152543a3230323630323130543039303030305a0d0a4454454e443a3230323630323130543039343530305a0d0a434c4153533a505249564154450d0a5354415455533a54454e5441544956450d0a4c4f434154494f4e3a4d61696e2073747265657420345c2c205072616775650d0a4f5247414e495a45523a6d61696c746f3a616c696365406578616d706c652e6f72670d0a415454454e4445453b434e3d4f7574736964653b50415254535441543d41434345505445443b5343484544554c452d5354415455533d332e373a6d61696c746f3a6f7574736964654065780d0a20616d706c652e6e65740d0a424547494e3a56414c41524d0d0a414354494f4e3a444953504c41590d0a4445534352495054494f4e3a72656d696e6465720d0a545249474745523a2d505431354d0d0a454e443a56414c41524d0d0a454e443a564556454e540d0a454e443a5643414c454e4441520d0a', 'dentist.ics', 4, 1796914585, 'bf89e34eb730f8645d32ddd1d220a212', 481, 'VEVENT', 1770714000, 1770716700, 'dentist', 1, 0, NULL);
INSERT INTO public.oc_calendarobjects VALUES (8, '\x424547494e3a5643414c454e4441520d0a56455253494f4e3a322e300d0a50524f4449443a2d2f2f6e657874636c6f756420666978747572652f2f454e0d0a424547494e3a564556454e540d0a5549443a6265737072656368756e670d0a44545354414d503a3230323630313031543030303030305a0d0a53554d4d4152593a4265737072656368756e6720436166c3a920c3bc0d0a445453544152543a3230323630343135543130303030305a0d0a4454454e443a3230323630343135543131303030305a0d0a4445534352495054494f4e3a4c696e65206f6e655c6e4c696e652074776f5c2c2077697468206120636f6d6d610d0a454e443a564556454e540d0a454e443a5643414c454e4441520d0a', 'besprechung.ics', 4, 1796914585, 'f6923a43b512650ecfa9f410fb75f7e0', 274, 'VEVENT', 1776247200, 1776250800, 'besprechung', 0, 0, NULL);
INSERT INTO public.oc_calendarobjects VALUES (9, '\x424547494e3a5643414c454e4441520d0a56455253494f4e3a322e300d0a50524f4449443a2d2f2f6e657874636c6f756420666978747572652f2f454e0d0a424547494e3a56544f444f0d0a5549443a6275792d6d696c6b0d0a44545354414d503a3230323630313031543030303030305a0d0a53554d4d4152593a427579206d696c6b0d0a4455453a3230323630333230543132303030305a0d0a5354415455533a4e454544532d414354494f4e0d0a5052494f524954593a350d0a454e443a56544f444f0d0a454e443a5643414c454e4441520d0a', 'buy-milk.ics', 5, 1796914585, '472e8170e76289b215d15b58aa0c314b', 215, 'VTODO', 0, 0, 'buy-milk', 0, 0, NULL);
INSERT INTO public.oc_calendarobjects VALUES (10, '\x424547494e3a5643414c454e4441520d0a56455253494f4e3a322e300d0a50524f4449443a2d2f2f6e657874636c6f756420666978747572652f2f454e0d0a424547494e3a564556454e540d0a5549443a706c616e6e696e672d310d0a44545354414d503a3230323630313031543030303030305a0d0a53554d4d4152593a506c616e6e696e6720310d0a445453544152543a3230323630353031543133303030305a0d0a4454454e443a3230323630353031543134303030305a0d0a454e443a564556454e540d0a454e443a5643414c454e4441520d0a', 'planning-1.ics', 6, 1796914585, 'c733110befd615f36290135183ff6369', 216, 'VEVENT', 1777640400, 1777644000, 'planning-1', 0, 0, NULL);
INSERT INTO public.oc_calendarobjects VALUES (11, '\x424547494e3a5643414c454e4441520d0a56455253494f4e3a322e300d0a50524f4449443a2d2f2f6e657874636c6f756420666978747572652f2f454e0d0a424547494e3a564556454e540d0a5549443a706c616e6e696e672d320d0a44545354414d503a3230323630313031543030303030305a0d0a53554d4d4152593a506c616e6e696e6720320d0a445453544152543a3230323630353032543133303030305a0d0a4454454e443a3230323630353032543134303030305a0d0a454e443a564556454e540d0a454e443a5643414c454e4441520d0a', 'planning-2.ics', 6, 1796914586, 'f4e873144a56dcbddf38beba380e5c1f', 216, 'VEVENT', 1777726800, 1777730400, 'planning-2', 0, 0, NULL);
INSERT INTO public.oc_calendarobjects VALUES (12, '\x424547494e3a5643414c454e4441520d0a56455253494f4e3a322e300d0a50524f4449443a2d2f2f6e657874636c6f756420666978747572652f2f454e0d0a424547494e3a564556454e540d0a5549443a706c616e6e696e672d330d0a44545354414d503a3230323630313031543030303030305a0d0a53554d4d4152593a506c616e6e696e6720330d0a445453544152543a3230323630353033543133303030305a0d0a4454454e443a3230323630353033543134303030305a0d0a454e443a564556454e540d0a454e443a5643414c454e4441520d0a', 'planning-3.ics', 6, 1796914586, 'd042df491932fcaa01d8e7dd04a3c0f1', 216, 'VEVENT', 1777813200, 1777816800, 'planning-3', 0, 0, NULL);
INSERT INTO public.oc_calendarobjects VALUES (13, '\x424547494e3a5643414c454e4441520d0a56455253494f4e3a322e300d0a50524f4449443a2d2f2f6e657874636c6f756420666978747572652f2f454e0d0a424547494e3a564556454e540d0a5549443a6f6c642d310d0a44545354414d503a3230323630313031543030303030305a0d0a53554d4d4152593a416c746572205465726d696e20310d0a445453544152543a3230323430333031543130303030305a0d0a4454454e443a3230323430333031543131303030305a0d0a454e443a564556454e540d0a454e443a5643414c454e4441520d0a', 'old-1.ics', 7, 1796914586, '5676fe9377b4a3d4620d945243ee9dfa', 215, 'VEVENT', 1709287200, 1709290800, 'old-1', 0, 0, NULL);
INSERT INTO public.oc_calendarobjects VALUES (14, '\x424547494e3a5643414c454e4441520d0a56455253494f4e3a322e300d0a50524f4449443a2d2f2f6e657874636c6f756420666978747572652f2f454e0d0a424547494e3a564556454e540d0a5549443a6f6c642d320d0a44545354414d503a3230323630313031543030303030305a0d0a53554d4d4152593a416c746572205465726d696e20320d0a445453544152543a3230323430333032543130303030305a0d0a4454454e443a3230323430333032543131303030305a0d0a454e443a564556454e540d0a454e443a5643414c454e4441520d0a', 'old-2.ics', 7, 1796914586, '2d0648e4413aba7b44964550b0a3a340', 215, 'VEVENT', 1709373600, 1709377200, 'old-2', 0, 0, NULL);
INSERT INTO public.oc_calendarobjects VALUES (15, '\x424547494e3a5643414c454e4441520d0a56455253494f4e3a322e300d0a50524f4449443a2d2f2f6e657874636c6f756420666978747572652f2f454e0d0a424547494e3a564556454e540d0a5549443a6b69636b6f66662d310d0a44545354414d503a3230323630313031543030303030305a0d0a53554d4d4152593a50726f6a656374207374657020310d0a445453544152543a3230323630363031543130303030305a0d0a4454454e443a3230323630363031543131303030305a0d0a454e443a564556454e540d0a454e443a5643414c454e4441520d0a', 'kickoff-1.ics', 9, 1796914586, '1572640afc12b3e282cb37a3c83493f6', 219, 'VEVENT', 1780308000, 1780311600, 'kickoff-1', 0, 0, NULL);
INSERT INTO public.oc_calendarobjects VALUES (16, '\x424547494e3a5643414c454e4441520d0a56455253494f4e3a322e300d0a50524f4449443a2d2f2f6e657874636c6f756420666978747572652f2f454e0d0a424547494e3a564556454e540d0a5549443a6b69636b6f66662d320d0a44545354414d503a3230323630313031543030303030305a0d0a53554d4d4152593a50726f6a656374207374657020320d0a445453544152543a3230323630363032543130303030305a0d0a4454454e443a3230323630363032543131303030305a0d0a454e443a564556454e540d0a454e443a5643414c454e4441520d0a', 'kickoff-2.ics', 9, 1796914586, '0bcbdd5a2eff252123a8872936949902', 219, 'VEVENT', 1780394400, 1780398000, 'kickoff-2', 0, 0, NULL);
INSERT INTO public.oc_calendarobjects VALUES (17, '\x424547494e3a5643414c454e4441520d0a56455253494f4e3a322e300d0a50524f4449443a2d2f2f6e657874636c6f756420666978747572652f2f454e0d0a424547494e3a564556454e540d0a5549443a63616e63656c6c65640d0a44545354414d503a3230323630313031543030303030305a0d0a53554d4d4152593a43616e63656c6c656420747269700d0a445453544152543a3230323630363031543038303030305a0d0a4454454e443a3230323630363031543138303030305a0d0a454e443a564556454e540d0a454e443a5643414c454e4441520d0a', 'cancelled-deleted.ics', 4, 1796914586, '664d2cf50f9966cfb82c63e06aac73a7', 219, 'VEVENT', 1780300800, 1780336800, 'cancelled', 0, 0, 1796914587);
INSERT INTO public.oc_calendarobjects VALUES (18, '\x424547494e3a5643414c454e4441520d0a56455253494f4e3a322e300d0a50524f4449443a2d2f2f6e657874636c6f756420666978747572652f2f454e0d0a424547494e3a564556454e540d0a5549443a736372617463682d310d0a44545354414d503a3230323630313031543030303030305a0d0a53554d4d4152593a53637261746368206576656e740d0a445453544152543a3230323630373031543038303030305a0d0a4454454e443a3230323630373031543039303030305a0d0a454e443a564556454e540d0a454e443a5643414c454e4441520d0a', 'scratch-1.ics', 10, 1796914587, '4afde23642fa2a21aea6aa89e258b5bb', 218, 'VEVENT', 1782892800, 1782896400, 'scratch-1', 0, 0, NULL);
INSERT INTO public.oc_calendarobjects VALUES (19, '\x424547494e3a5643414c454e4441520d0a56455253494f4e3a322e300d0a50524f4449443a2d2f2f53616272652f2f536162726520564f626a65637420342e352e362f2f454e0d0a43414c5343414c453a475245474f5249414e0d0a424547494e3a564556454e540d0a5549443a49683854455a6750664f44667034316d636e524342626f373470554256464b510d0a44545354414d503a3230323631323130543134353632375a0d0a53554d4d4152593a4578616d706c65206576656e74202d206f70656e206d65210d0a445453544152543a3230323631323137543130303030305a0d0a4454454e443a3230323631323137543131303030305a0d0a4445534352495054494f4e3a57656c636f6d6520746f204e657874636c6f75642043616c656e646172215c6e5c6e5468697320697320612073616d706c65206576656e74202d206578706c0d0a206f72652074686520666c65786962696c697479206f6620706c616e6e696e672077697468204e657874636c6f75642043616c656e646172206279206d616b696e6720616e7920656469740d0a207320796f752077616e74215c6e5c6e57697468204e657874636c6f75642043616c656e6461725c2c20796f752063616e3a5c6e2d204372656174655c2c20656469745c2c20616e64206d0d0a20616e616765206576656e7473206566666f72746c6573736c792e5c6e2d20437265617465206d756c7469706c652063616c656e6461727320616e64207368617265207468656d207769740d0a2068207465616d6d617465735c2c20667269656e64735c2c206f722066616d696c792e5c6e2d20436865636b20617661696c6162696c69747920616e6420646973706c617920796f7572200d0a20627573792074696d657320746f206f74686572732e5c6e2d205365616d6c6573736c7920696e746567726174652077697468206170707320616e642064657669636573207669612043610d0a206c4441562e5c6e2d20437573746f6d697a6520796f757220657870657269656e63653a207363686564756c6520726563757272696e67206576656e74735c2c2061646a757374206e6f740d0a20696669636174696f6e7320616e64206f746865722073657474696e67732e0d0a454e443a564556454e540d0a454e443a5643414c454e4441520d0a', 'Ih8TEZgPfODfp41mcnRCBbo74pUBVFKQ.ics', 11, 1796914587, '72c1687f34ac9b8091cec49878e5a9da', 853, 'VEVENT', 1797501600, 1797505200, 'Ih8TEZgPfODfp41mcnRCBbo74pUBVFKQ', 0, 0, NULL);
INSERT INTO public.oc_calendarobjects VALUES (20, '\x424547494e3a5643414c454e4441520d0a56455253494f4e3a322e300d0a43414c5343414c453a475245474f5249414e0d0a50524f4449443a2d2f2f49444e206e657874636c6f75642e636f6d2f2f42697274686461792063616c656e6461722f2f454e0d0a424547494e3a564556454e540d0a44545354414d503a3230323631323130543134353632395a0d0a445453544152543b56414c55453d444154453a31393835303531340d0a4454454e443b56414c55453d444154453a31393835303531350d0a5549443a636172642d616c6963652d636f6e74616374732d3030340d0a5252554c453a465245513d594541524c590d0a53554d4d4152593af09f8e8220436f6e74616374303034204578616d706c65202831393835290d0a5452414e53503a5452414e53504152454e540d0a582d4e455854434c4f55442d42432d4649454c442d545950453a424441590d0a582d4e455854434c4f55442d42432d554e4b4e4f574e2d594541523a300d0a582d4e455854434c4f55442d42432d594541523a313938350d0a424547494e3a56414c41524d0d0a545249474745523b56414c55453d4455524154494f4e3a505439480d0a414354494f4e3a444953504c41590d0a4445534352495054494f4e3af09f8e8220436f6e74616374303034204578616d706c65202831393835290d0a454e443a56414c41524d0d0a454e443a564556454e540d0a454e443a5643414c454e4441520d0a', 'contacts-card-004.vcf.ics', 12, 1796914589, '5dd41d16d29c09e8ba2e67dc2d816ce0', 537, 'VEVENT', 484876800, 2145916800, 'card-alice-contacts-004', 0, 0, NULL);
INSERT INTO public.oc_calendarobjects VALUES (21, '\x424547494e3a5643414c454e4441520d0a56455253494f4e3a322e300d0a43414c5343414c453a475245474f5249414e0d0a50524f4449443a2d2f2f49444e206e657874636c6f75642e636f6d2f2f42697274686461792063616c656e6461722f2f454e0d0a424547494e3a564556454e540d0a44545354414d503a3230323631323130543134353633305a0d0a445453544152543b56414c55453d444154453a31393835303931380d0a4454454e443b56414c55453d444154453a31393835303931390d0a5549443a636172642d616c6963652d636f6e74616374732d3030380d0a5252554c453a465245513d594541524c590d0a53554d4d4152593af09f8e8220436f6e74616374303038204578616d706c65202831393835290d0a5452414e53503a5452414e53504152454e540d0a582d4e455854434c4f55442d42432d4649454c442d545950453a424441590d0a582d4e455854434c4f55442d42432d554e4b4e4f574e2d594541523a300d0a582d4e455854434c4f55442d42432d594541523a313938350d0a424547494e3a56414c41524d0d0a545249474745523b56414c55453d4455524154494f4e3a505439480d0a414354494f4e3a444953504c41590d0a4445534352495054494f4e3af09f8e8220436f6e74616374303038204578616d706c65202831393835290d0a454e443a56414c41524d0d0a454e443a564556454e540d0a454e443a5643414c454e4441520d0a', 'contacts-card-008.vcf.ics', 12, 1796914590, 'fd01baa625d4b2a558c4b93bc9f79003', 537, 'VEVENT', 495849600, 2145916800, 'card-alice-contacts-008', 0, 0, NULL);
INSERT INTO public.oc_calendarobjects VALUES (22, '\x424547494e3a5643414c454e4441520d0a56455253494f4e3a322e300d0a43414c5343414c453a475245474f5249414e0d0a50524f4449443a2d2f2f49444e206e657874636c6f75642e636f6d2f2f42697274686461792063616c656e6461722f2f454e0d0a424547494e3a564556454e540d0a44545354414d503a3230323631323130543134353633305a0d0a445453544152543b56414c55453d444154453a31393835303431330d0a4454454e443b56414c55453d444154453a31393835303431340d0a5549443a636172642d616c6963652d636f6e74616374732d3031320d0a5252554c453a465245513d594541524c590d0a53554d4d4152593af09f8e8220436f6e74616374303132204578616d706c65202831393835290d0a5452414e53503a5452414e53504152454e540d0a582d4e455854434c4f55442d42432d4649454c442d545950453a424441590d0a582d4e455854434c4f55442d42432d554e4b4e4f574e2d594541523a300d0a582d4e455854434c4f55442d42432d594541523a313938350d0a424547494e3a56414c41524d0d0a545249474745523b56414c55453d4455524154494f4e3a505439480d0a414354494f4e3a444953504c41590d0a4445534352495054494f4e3af09f8e8220436f6e74616374303132204578616d706c65202831393835290d0a454e443a56414c41524d0d0a454e443a564556454e540d0a454e443a5643414c454e4441520d0a', 'contacts-card-012.vcf.ics', 12, 1796914590, 'ae99d8812d1efc12ac8413f38d13cfae', 537, 'VEVENT', 482198400, 2145916800, 'card-alice-contacts-012', 0, 0, NULL);
INSERT INTO public.oc_calendarobjects VALUES (23, '\x424547494e3a5643414c454e4441520d0a56455253494f4e3a322e300d0a43414c5343414c453a475245474f5249414e0d0a50524f4449443a2d2f2f49444e206e657874636c6f75642e636f6d2f2f42697274686461792063616c656e6461722f2f454e0d0a424547494e3a564556454e540d0a44545354414d503a3230323631323130543134353633315a0d0a445453544152543b56414c55453d444154453a31393835303531340d0a4454454e443b56414c55453d444154453a31393835303531350d0a5549443a636172642d616c6963652d667269656e64732d3030340d0a5252554c453a465245513d594541524c590d0a53554d4d4152593af09f8e8220436f6e74616374303034204578616d706c65202831393835290d0a5452414e53503a5452414e53504152454e540d0a582d4e455854434c4f55442d42432d4649454c442d545950453a424441590d0a582d4e455854434c4f55442d42432d554e4b4e4f574e2d594541523a300d0a582d4e455854434c4f55442d42432d594541523a313938350d0a424547494e3a56414c41524d0d0a545249474745523b56414c55453d4455524154494f4e3a505439480d0a414354494f4e3a444953504c41590d0a4445534352495054494f4e3af09f8e8220436f6e74616374303034204578616d706c65202831393835290d0a454e443a56414c41524d0d0a454e443a564556454e540d0a454e443a5643414c454e4441520d0a', 'friends-card-004.vcf.ics', 12, 1796914591, '8b8051af0f586d61b6656b61c7677c34', 536, 'VEVENT', 484876800, 2145916800, 'card-alice-friends-004', 0, 0, NULL);


--
-- Data for Name: oc_calendars; Type: TABLE DATA; Schema: public; Owner: -
--

INSERT INTO public.oc_calendars VALUES (1, 'principals/users/admin', 'Personal', 'personal', 2, NULL, 0, '#00679e', NULL, 'VEVENT', 0, NULL, NULL, NULL);
INSERT INTO public.oc_calendars VALUES (2, 'principals/users/admin', 'Contact birthdays', 'contact_birthdays', 3, NULL, 0, '#E9D859', NULL, 'VEVENT', 0, NULL, NULL, NULL);
INSERT INTO public.oc_calendars VALUES (3, 'principals/system/system', 'Contact birthdays', 'contact_birthdays', 1, NULL, 0, '#E9D859', NULL, 'VEVENT', 0, NULL, NULL, NULL);
INSERT INTO public.oc_calendars VALUES (8, 'principals/users/bob', 'Personal', 'personal', 2, NULL, 0, '#00679e', NULL, 'VEVENT', 0, NULL, NULL, NULL);
INSERT INTO public.oc_calendars VALUES (5, 'principals/users/alice', 'Tasks', 'tasks', 2, NULL, 0, '#795aa4', NULL, 'VTODO', 0, NULL, NULL, NULL);
INSERT INTO public.oc_calendars VALUES (6, 'principals/users/alice', 'Work', 'work', 4, NULL, 0, '#1d2d44', NULL, 'VEVENT', 0, NULL, NULL, NULL);
INSERT INTO public.oc_calendars VALUES (7, 'principals/users/alice', 'Archiv 2024 (ä)', 'archive', 3, NULL, 0, '#6a994e', NULL, 'VEVENT', 0, NULL, NULL, NULL);
INSERT INTO public.oc_calendars VALUES (9, 'principals/users/bob', 'Projects', 'projects', 3, NULL, 0, '#c1121f', NULL, 'VEVENT', 0, NULL, NULL, NULL);
INSERT INTO public.oc_calendars VALUES (4, 'principals/users/alice', 'Personal', 'personal', 8, NULL, 0, '#00679e', NULL, 'VEVENT', 0, NULL, NULL, NULL);
INSERT INTO public.oc_calendars VALUES (10, 'principals/users/alice', 'Scratch', 'scratch', 2, NULL, 0, '#999999', NULL, 'VEVENT', 0, 1796914587, NULL, NULL);
INSERT INTO public.oc_calendars VALUES (11, 'principals/users/carol', 'Personal', 'personal', 2, NULL, 0, '#00679e', NULL, 'VEVENT', 0, NULL, NULL, NULL);
INSERT INTO public.oc_calendars VALUES (12, 'principals/users/alice', 'Contact birthdays', 'contact_birthdays', 5, NULL, 0, '#E9D859', NULL, 'VEVENT', 0, NULL, NULL, NULL);
INSERT INTO public.oc_calendars VALUES (13, 'principals/users/bob', 'Contact birthdays', 'contact_birthdays', 1, NULL, 0, '#E9D859', NULL, 'VEVENT', 0, NULL, NULL, NULL);


--
-- Data for Name: oc_calendars_federated; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: oc_calendarsubscriptions; Type: TABLE DATA; Schema: public; Owner: -
--

INSERT INTO public.oc_calendarsubscriptions VALUES (1, 'holidays', 'principals/users/alice', 'Holidays', NULL, 0, NULL, NULL, NULL, NULL, 1796914589, 1, 'https://calendar.invalid/holidays.ics');


--
-- Data for Name: oc_cards; Type: TABLE DATA; Schema: public; Owner: -
--

INSERT INTO public.oc_cards VALUES (23, 4, '\x424547494e3a56434152440d0a56455253494f4e3a332e300d0a5549443a636172642d626f622d636f6e74616374732d3030310d0a464e3a436f6e74616374303031204578616d706c650d0a4e3a4578616d706c653b436f6e746163743030313b3b3b0d0a454d41494c3b545950453d574f524b3a63303031406578616d706c652e6f72670d0a54454c3b545950453d43454c4c3a2b343933303030303030310d0a454e443a56434152440d0a', 'card-001.vcf', 1796914591, 'd515da70de083d2369045e7f72299db3', 173, 'card-bob-contacts-001');
INSERT INTO public.oc_cards VALUES (2, 1, '\x424547494e3a56434152440d0a56455253494f4e3a332e300d0a50524f4449443a2d2f2f53616272652f2f536162726520564f626a65637420342e352e362f2f454e0d0a5549443a616c6963650d0a464e3b582d4e432d53434f50453d76322d6665646572617465643a416c6963650d0a4e3b582d4e432d53434f50453d76322d6665646572617465643a416c6963653b3b3b3b0d0a454d41494c3b545950453d4f544845523b582d4e432d53434f50453d76322d6665646572617465643a616c696365406578616d706c652e6f72670d0a50484f544f3b454e434f44494e473d623b545950453d696d6167652f706e673b303d76322d6665646572617465643a6956424f5277304b47676f414141414e5355684555674141416741410d0a20414149414341594141414430654e5436414141414358424957584d41414137454141414f784147564b7734624141416557556c45515652346e4f336431334a6331396d6734512b4a424d0d0a2047634d795652444749435a5374597471746d5475666b5035394c6d3475595335697171546d51475a53497743794a46496c4941694241674d6a6450516579666c763643516b6b6536304f0d0a2036336d4f624e6e5633793678434c79393931357264637a4e4c4e59434143684b5a364d7641414449547741415149454541414155534141415149454541414155534141415149454541410d0a2041555341414151494545414141555341414151494545414141555341414151494545414141555341414151494545414141555341414151494545414141555341414151494545414141550d0a2053414141514945454141415553414141514945454141415553414141514945454141415553414141514945454141415553414141514945454141415553414141514945454141415553410d0a2041415149454541414155534141415149454541414155534141415149454541414155534141415149454541414155534141415149454541414155534141415149454541414155534141410d0a2051494545414141555341414151494545414141555341414151494545414141555341414151494545414141555341414151494545414141555341414151494545414141555341414151490d0a2045454141415553414141514945454141415553414141514945454141415553414141514945454141415553414141514945454141415553414141514945454141415553414141514945450d0a2041414155534141415149454541414155534141415149454541414155534141415149454541414155534141415149454541414155534141415149454541414155534141415149454541410d0a2041555341414151494545414141555341414151494545414141555341414151494545414141555341414151494545414141555341414151494545414141555341414151494545414141550d0a2053414141514945454141415553414141514945454141415553414141514945454141415553414141514945454141415553414141514945454141415553414141514945454141415553410d0a2041415149454541414155534141415149454541414155534141415149454541414155534141415149454541414155534141415149454541414155534141415149454541414155534141410d0a2051494545414141555341414151494545414141555341414151494545414141555341414151494545414141555341414151494545414141555341414151494545414141555341414151490d0a2045454141415553414141514945454141415553414141514945454141415553414141514945454141415553414141514945454141415553414141514945454141415553414141514945450d0a2041414155534141415149454541414155534141415149454541414155534141415149454541414155534141415149454541414155714c765246774455782b7a3059767a762f2f563173730d0a202f2f372f397850733732483037322b55426541674461784f4331707a453150702f7338372f3566343846414c51526a774367446452714555505852354c4f6548782f4b755a6d6c704c4f0d0a2041504952414e414766727a7a4c4f5a6e6c355050476272324e506b4d4941384241473167344d73387635674872343945725a5a6c464a435941494157747a692f477438505432615a39660d0a204c46556a792b397a7a4c4c4341744151417462756a47534653722b623657442f7a445977426f4277494157747841357566794477636e592b6e565774615a5150304a41476868497a2f4d0d0a20784d7a6b5174615a6c556f31686d2b6d58584541704363416f495531366e6138787744512b675141744b6a56356657343939313451325a506a632f48324f505a68737747366b4d4151490d0a207536382f5659724b3157476a5a2f304a3441304e4945414c536f52742b4762335341414f39474145414c656a3432482b4e50476e734c666e566c5065353932356848454d4337457744510d0a20676d35392b6154526c7841522b5a63674176556a414b4446564e61726366757230555a66526b543863786e697331654e76677a674c5167416144483342795a69656246354e754a70394c0d0a207349774e7352414e426942707673462b37776a5a476f5a64794b474b6750415141745a4735364b5237666e3272305a667a4b712f6d562b48373457614d764133684441674261534c4f750d0a2076666359414671504149415755617446444635767a6c2b30503978354667747a4b34322b444f414e4341426f45542f656552377a7338754e766f7a58716c56724d5854444155485153670d0a20514174496942667a544832762b4e4e4f766a4365443142414330674d574631615a2f3065374638316678354f464d6f79384432435142414331673650704956437656526c2f47483272320d0a20757854417677674161414774636e76392f71324a57466c65622f526c414a7367414b444a6a667a774971596e46787039475a7579766c614a4f303279545448772b7751414e4c6b55422b0d0a203530646e624568552b4f3166317a49787751424b31434145415457313270784c3176782b722b7555644f3759374c6e782b762b2b6447524577386d59746e6f2f4e4a5068756f487745410d0a2054657a4f31364f78746c71702b2b65654f72732f336a392f49487132644e583973794f384441697451414241453075317865374a4d2f75697137737a546c38386d4f547a6233383147700d0a205831356c2b3141435554414e436b6e6f2f4e782f68507333582f3349364f6a6a6a78346236496944683735584464507a3869596e6c784c65345054435435624b412b42414130715654660d0a202f672b66324256626537736a49754c3070555052306447525a45367a4856734d2f4a6f4167435a5557612f47384d3030652b7566504c762f502f397a333434746366533933556e6d504c0d0a20342f4658505453306b2b473368334167436130494f4269566865584576793261664f37507656662f2f77637072484142484e65336f68494143674b6157362f662f767a2f392f3865476c0d0a204e43384352767938673247746c757a6a67586367414b444a7a4d30737865503755306b2b2b3869703362467465382b762f396e4a3362466a56322b5365664f7a792f486f37764d6b6e770d0a203238477745415453626c76763866627244733738504c61653843414d3148414541547164562b50766b766c644f58447233326e35394a2b4237417738484a5746705954666235774e73520d0a20414e4245487431394869396670486c7a767265764a34362b742b65312f3973484677354764302b61585145726c576f4d33335241454451624151424e4a4f5557757163764849794e6c760d0a20783339335447652b6632762f352f72494e554c7a554362303841514a4e59576c694e683050506b6e332b5272662f6633456d3061364145524654452f4d7839726a2b75786f43623038410d0a20514a4d59756a4553315571362f664e50582f6a39462f334f585037395148685837674a41637845413043514745723474662b546b37756a62756556332f7a3837392f54476b564e7064670d0a20574d694c6a377a5669536b77324274794d416f416d4d2f766769706963576b6e332b68357638646e2f753670466b31374336736837337668315039766e416d784541304152533378342f0d0a2032372b35352f736666587730365856344441444e5177424167363275564f4c757432504a506e2f6e6e743434636e4a7a742f6233486434652b342f7353485974497a2f4f784d7a6b71320d0a2053664432796541494147532f3173664c50662f6e39782f754e306a7745693069353142445a504145434433666f7937532f45632f3176396776392f4e57306a774747626f3547746571450d0a20494767304151414e4e44552b482b4d2f70567366333775744a3036393451592f68302f75696a33372b784a64556354692f4570386e33432f4132427a42414130304b33454c38576475580d0a2049344f6a73333250377664337a30353851764131377a4741416154514241673151727462696465492f38743133576c7a6f4166727a7a5042626d6c70504f4148366641494147755438770d0a20455575763070325331374f6c4b30357663507a76487a6c79636e6673506269397a6c66304c3756714c656d70683841664577445149494f70622f396650687a6450572f2f562f7a434a320d0a206e764167786545774451534149414775446c7a464938766a2b56644d5a4866337133582b4158507a6c657079743576526454722b4c4a772b6d6b4d34434e4351426f674d467254364e570d0a2053376355726d644c313661332f39334967614d37347543786e5857366f74657a4d7941306a6743417a477131694d48457a372f50396839357039762f76376a30576471374150647654630d0a20544b306e72534763447243514449374e4864352f487978564c53475a632b505661667a2f6e736548523076506b79777331615836764537612f54726f5141586b384151476170623376330d0a2037647a36316d2f2f2f39624f50623378336874754a50536d5572384d436279654149434d6c685a57342b48515a4e495a6c7a34374868317673666e505271373835555464507574314a700d0a20374f78624f526c306c6e41502b564149434d686d364d527256535454716a2f3476362f73492b392f4752324c4b31753636662b56734431397746674e77454147535565677663777964320d0a20312f334e2f5a34745858482b485a63552f704862583431475a5431744741472f4a6741676b3946484c324a36596948706a4374312f76622f6e352f376c375372415a5958312b4c2b72590d0a206d6b4d34426645774351536571582f7a71374f704d74327a7431646e2f73337263747957662f777034416b4a634167417a5756697078373976787044504f58446f55323762334a5076380d0a2079352b6e66526e77707764544d5475396d4851473843384341444b3438383159724b366b3366416d3165332f5831784f76426f67496d4c492b5143516a5143414441622b6b66626c76370d0a203464573935353639382f7376646758787a2f59472f53475950586e306243485a4b4266794d41494c477038595559657a7962644d616c7a3435485a7833582f6d386b395a34413837504c0d0a2038656a753836517a674a384a414567733962662f6950532f6d483978345a4e6a306433546c5852476a6e396667414341704b71565767782f6c5861762b30504864385768453775537a760d0a206a46316d3364635362786f346148513839696157453136517841414542534477596d6b763879712f664f6633386b3963754731556f31686d34344941685345774351554f6f74626c4f750d0a202f642f4936517348592f764f72556c6e704e3478455241416b4d7a4c6d61563466473871365977504c78324d625475324a4a33785778326448636d6a593370694963596570583178456b0d0a206f6e414343527765736a555575387071332f69354e4a5033386a71523844524c674c414b6b4a41456967566f735954487a3766317547746638624f5868735a7877366e766246773776660d0a206a4d6661536958704443695a4149414548743937486939664c43576463656e545047762f4e354c364c734471796e7263546278394d70524d414541434f513632795845622f76666b32480d0a207a496e6743516a6743414f6c743674525950427965547a6a6830664663637a72543266794e394f376245427863504a7030782b75684654452b6d5055495a536955416f4d3647623478450d0a2070564a4e4f715052332f352f6b574d485173634551786f43414f6f7339532b737a677a4c38446272374a58443064755837676a69694a2b44716c7031516844556d7743414f6870374e420d0a207454452f4e4a5a35792b64436a364d712f3933306858643264632b504f7870444d574631626a2b3647306a3153675241494136696a4832765863572f2f2b455938426f44554a414b69540d0a20745a564b3350306d37624b3162647533784a6e4c6835504f65465048507467542b773574547a726a78377650593246754f656b4d4b493041674471352b2b3159724b36734a35317838640d0a204e6a30646e56754c582f47376e3865647137414c56714c5161766a795364416155524146416e743735732f37582f47376d6334544641367030566f545143414f7067656d49687868362f0d0a205344726a344e47646365546b3771517a337461757662337833726e395357664d5469334754772b6d6b3836416b67674171494e625758622b61387a425035766c5a55426f4c514941336c0d0a204731556f76686d326d66543364326473546c7a35746a376639477a6e39384e48713264435764385742674970615831704c4f67464949414868484477596e596d6c684e656d4d307863500d0a2052642f4f356c6a3776354765725631782f754f6a53576573723158697a6c646a535764414b515141764b5042484c662f4d397865727765504161423143414234427939664c4d656a65310d0a204e4a5a2f54323963545a2f755a612b372b52552b66327836363932354c4f6d42795a69386d526c306c6e51416b45414c7944775774506f315a4c75302f3970552b504e2b58612f3966700d0a2036496773357851344a686a656e51434174315372525178644c3366742f305a79584f2b6472386169737037327845566f6477494133744c6a2b314d784e374f55644d61426f7a766a794b0d0a206e6d5850752f6b58324874736652392f596b6e62473874426233767074494f6750616e514341747a54775a667262304b3379387439763562674c4d4a6a683443566f5a77494133734c530d0a20713756344f4a6a32694e714f466c6a377635474c6e78794c727136305031352b656a416473394f4c535764414f784d413842614762343545705a4c32476654704377646a2b36367453570d0a20656b307476584532657570462b353448774165487343414e35436a72586f72666279333239642b55763675786444313063693853494d61467343414e3751324f505a6d427166547a716a0d0a207436386e7a6d6234427033536835634f52642b4f744c73587a733875783439336e6965644165314b414d4162797648742f2b496e78364b727537582f656e5a306473524665774a4130320d0a2072746e7a4351326470714a65352b6b3334762b6d592f2b572b7a726e79652f6a484739385050596a487857517a516a6751417649473733347a483673703630686e376a2b79496f2b2b310d0a203174722f6a52772b7553734f4874325a64456131556f336847326c50593452324a4144674465533433647a664a742f2b6635486a5a555948424d47624577437753644f54437a483636450d0a20585347613238396e386a6c7a343748683264616338797950466e412b3147414d416d4458795a2f6c766d42782b313774722f6a577a667454552b2b4f6841386a6e7541734362455143770d0a20436456714c595a76706e2f4f334f70722f7a65535930766a75392b4d7864704b4a666b6361426343414462683463426b386a664e65376631784c6e2b316c37377635467a56342f45316d0d0a2030395357657372566269546f59564774417542414273776b434767326375744d48612f34313064586647523338366d6e794f787743776565333530776271614835324f5237646e556f2b0d0a20703131762f2f386978324f4173636376596e706949666b636141634341503741344c576e5555753834667a2b777a7669325074376b73356f74424d66376f32394237596e6e2b4d7541470d0a20794f4149412f4d486a4e79332f31636a6e44415548444e306569576e5643455077524151432f342f4739715a69625358766d664564482b36333933386a6c444673444c793673787350420d0a207965527a6f4e554a415067644f57346e662f445267646978757a66356e476177652f2b324f486c6d582f49354867504148784d417349476c56327678594841692b5a785362762f2f34730d0a207066306d39312f4f6a75383569665855342b4231715a4149414e334c3435457058316174495a57376631784c6d7252354c4f614459662f666c6f645064304a5a315271395669384c6f440d0a206775443343414459514937627942662b664c5274312f35765a4d765772697a524d33544e59774434505758393549464e476e733847382f4835355050616265542f7a597278324f5032650d0a206e462b4f6e2b64504935304b6f45414c7a4759495a766a2f734f3734686a4837543332762b4e76482f2b514f7a636b2f3746787877374f454b7245674477473275726c626a7a64666f390d0a20355850736a4e65734f6a702b50695934745163446b374738744a5a3844725369376b5a664144536265392b4f782b724b65764935793474723866582f665a523854724e615730312f63740d0a202f3657695675667a55576e2f793339354c50676c596a414f41336276306a7a32336a472f2f6e6879787a536a66346a79634341463744497744344e7a4f5472324c307878654e76677a710d0a2061484c6b5a55772b66646e6f7934436d49774467332b5436396b3965412f3563346238514150425031576f74686d2b4f4e766f79534f443231324f7876705a325579646f4e5149412f750d0a206e68344751737a7138302b6a4a49594756704c653766476d2f305a554254455144775477365161572f2b664f48584241424578507a73636a79362b377a526c3046435478354f782b78550d0a2032714f646f5a5549414969497765736a55617656476e305a4a4a5a6a6830646f4651494177734578706667353942703946644163424144466533782f4b6d616e33526f7577634c6363760d0a2078342b316d6a4c774f61676743676546344f4b34732f622f695a414b426f79347472385742676f7447585155626644302f47347678716f793844476b3441554c54686d364e52576264420d0a2054456d7131566f4d335268703947564177776b41696d614c3244494e654f6b544241446c477639704c7036507a5466364d6d69416d636b46687a35525041464173587a374c35755841530d0a206d64414b4249363276567550764e574b4d76677761362b2b3159724b3555476e305a3044414367434c642f575973567062584733305a4e4e4461616b5545556a5142514a48632f6958430d0a205979444b4a67416f7a73797a567a48793430796a4c344d6d4d505a344e7162474678703947644151416f446944487a7057782f2f596b6b6770524941464b5661726358517a64464758770d0a205a4e5a506a6d5346517254676969504e324e76674449366675687956696358306b2b353879567733486f2b4d376b6339725a7a4f5372755066646550493553777572385842774d73372f0d0a2036556a795764424d42414246796648795830646e522f79502f336b6c64757a656d6e78574f31745a586f2f7668352f462b6c723670586f44313534494149726a45514446574a68626a680d0a202f76506b382b352f54466733373531384857337534342f33476558387150376b37462f4f78796c6c6e514c415141785269384e684b316176706e7656662f656a4c356a464a382f5064540d0a205765625561725559394449676852454146435048442f692b485676697a4a5844796565553475535a6662483334505973737761764f53475173676741697644542f656d596e56354d50750d0a2066793579656973374d6a2b5a7953394765366f7a4933737869503730396c6d51584e5141425168467737767558365a5657532f69394f5245656d714271305179514645514330766558460d0a207462672f4d4a46387a744833397353426f7a75537a796e4e396c316234384e4c68374c4d756a38774563754c61316c6d51614d4a414e7265384d3352714b78586b382f78386c3836482f0d0a2038747a372f62796e6f31626e396c6f796a4b4941426f657a6c652f75765a30685558507a325766453670507278304b4c627679724f30306b46526c454941304e62476e387a46733947580d0a20796565632f2f686f624f6d3172315971485a3064636555764a374c4d656a62364d6961657a47575a4259306b414768727556377138764a66656c662f6c6d64506741683341536944414b0d0a2042747261395634383758365a2f6e376a327750553664335a643854756e324875794c6b3266792f48752b38383159724b2b6c66323845476b6b41304c6275665473574b387672796564630d0a202b57756557394e45664a7a704c73444b306c72637a33415145545353414b42743363707838453948766d6654524a7a2f303948597571306e79367742577750543567514162576e6d32610d0a2073592b57456d2b5a77504c6879496e5874366b382f685a3930396e5845703032714c4a772b6e3438587a394c744851714d49414e70537270653472763431333474702f4b772f303534410d0a2045586d576b454b6a4341446154713161692b45623651393232625a3953357a74642f4250626b644f376f37444a335a6c6d5456306653527136512b5168495951414c53646830505034740d0a205838537649356c7a342f48703164447635706850354d4c774d757646794f4832342f797a494c63684d41744a324261336b4f2f724831622b4e632b757859645064305a5a6d56367941700d0a2079453041304659573570626a787a76506b383835656d7050484479324d2f6b635871393357302b6375336f6b7936776668702f46713566703779684262674b41746a4a346653527131660d0a205150626675742f572b3471356c6542717857617a463830774642744238425146764a38645a326430395858507a30655049352f4c37337a7532505051663673737a79474942324a41426f0d0a20477a38396d49375a716654727473392f66435332626e5077547a5049645162447a2f744b764d677943334952414c534e584e2f5348507a545050712f4f4245646e586c575974675a6b480d0a20596a4147674c79307472385742674d766d63506676373472317a2b35505059584e32374f364e307863505a706c3137397578574d31777467546b4967426f433764766a736236576958350d0a206e43752b2f546564584c7378727131573473343359316c6d51513443674c6151592b76666a6f364f36502f43322f2f4e35757956513746393539597373334a744d5130354341426133730d0a205354755867322b6a4c356e50632f637642504d2b726f37496a4c6d55356b485039704e7162473537504d67745145414330763338452f6276383371317837416b533443304437454143300d0a20745057316170626e737231395051372b61574c37446d325045782f75797a4a722b4f5a6f5643744f434b4c314351426132723376786d4e6c615333356e45756648592b75626e39646d6c0d0a206d754f7a524c7231626a776542456c6c6d516b70396f744c53424c78333877383875664849737476626d3261427030474d41326f41416f475739654c345954332b595354376e794d6e640d0a2063536a542b664f38766536657a726a7779624573737837646d3471584c35617a7a494a55424141747938352f2f4e6256762b665a453642577132553564774a534567433070467131466b0d0a204d3352704c5036653770696f756635666c5779627337656d7033484471653532374e3050576e55664d754943314d414e435376733930527675357134656a64317450386a6e55543634370d0a204e6e4d7a532f48542f616b73737941464155424c79725557322b332f316e5035383377724e68775152437354414c536368626d562b4f484f732b527a64752f6246752b665035423844760d0a205856323963543536346579544c72776342454c432b6d5834594b4b516741577337513961645271365a2f2b48726c43392f2b573157756e51457236395559766a6d615a5262556d7743670d0a2035517865532f2f79583051342b4b654676582f2b514f7a5a3335646c6c74554174436f4251457435386e4136586b7939536a376e2f664d485974652b62636e6e6b4536756f3575666a620d0a20364d3853647a57575a4250516b41577371744c7a4f392f4a667863426e5336502f69524852306447535a5a576441577045416f4757734c4b33486734483065374433397658452b5577760d0a206b5a484f7a6a32393863474667316c6d33666c364e4e6258716c6c6d51623049414672473846656a736235575354376e3071634f2f6d6b587556344758466c656a3376666a57655a42660d0a205869707877745939445776377968732f32486f322f486c69797a636d314e446655694147674a45302f6e596e4c6b5a66493568302f7369734d6e48667a544c6a6f374f2b4c79582f4b730d0a20356e6a362f557938654c36595a526255677743674a655236796371332f2f6154367a46416843574274425942514e4e625836764737612f486b732f703675364d53353864547a364876500d0a20596633684848542b2f4e4d6d766f2b6b6957546171674867514154652f2b642b4f787370522b7539567a2f55656974382f42502b336f366c2f7a48424f383848493566726964667074710d0a2071416342514e4f376c65766c5032762f32396146543437476c7133645757626c4f71674b337055416f4b6d39654c345954372b665354356e313134482f37537a6e6931646365475459310d0a206c6d2f5841377a314856384b34454145307431394b714b312b6369457962787445677556344772465a724d58516a7a336b5638433445414532726c76454861622b542f397265736666330d0a207849476a4f37504d736871415669414161467266442b65356c66726575514f7865372b4466307151367937417a4c4e584d664a442b6b64583843344541453172494e4f334b47762f79330d0a20483538785052315a586e7835365841576c32416f436d394f726c5370626c56467533396354356a783338553470743233766962502f684c4c5075665463657138767257576242327841410d0a204e4b58425442757158507230574854332b4774516b71742f7a374d6e774e70714a65356b324d414b337061666644536c58433952756631666e76665048346864652f4f38383548724d520d0a2061384451464130336e7963435a6550482b56664d3742597a766a794b6e647965665158446f36386f58662b452b7a385878735073737365464d43674b6154612b332f31622f6c7552564d0d0a20382b6e2f36386e6f794c5478673773414e43734251464e5a575671502b37636d6b732f70366e4c7754386c323765324e397a2f4b732f506a375a756a55566d765a706b466230494130460d0a205275667a5561363275563548504f39682b4f626473642f464f79584873434c4c31616a5965446b316c6d775a7351414453565847756e76667a487566346a735733486c69797a37416c410d0a204d2b71596d316c3065445541464d59644141416f6b4141416741494a4141416f6b4141416741494a4141416f6b4141416741494a4141416f6b4141416741494a4141416f6b41414167410d0a20494a4141416f6b4141416741494a4141416f6b4141416741494a4141416f6b4141416741494a4141416f6b4141416741494a4141416f6b4141416741494a4141416f6b4141416741494a0d0a204141416f6b4141416741494a4141416f6b4141416741494a4141416f6b4141416741494a4141416f6b4141416741494a4141416f6b4141416741494a4141416f6b4141416741494a41410d0a20416f6b4141416741494a4141416f6b4141416741494a4141416f6b4141416741494a4141416f6b4141416741494a4141416f6b4141416741494a4141416f6b4141416741494a4141416f0d0a206b4141416741494a4141416f6b4141416741494a4141416f6b4141416741494a4141416f6b4141416741494a4141416f6b4141416741494a4141416f6b4141416741494a4141416f6b410d0a2041416741494a4141416f6b4141416741494a4141416f6b4141416741494a4141416f6b4141416741494a4141416f6b4141416741494a4141416f6b4141416741494a4141416f6b4141410d0a206741494a4141416f6b4141416741494a4141416f6b4141416741494a4141416f6b4141416741494a4141416f6b4141416741494a4141416f6b4141416741494a4141416f6b41414167410d0a20494a4141416f6b4141416741494a4141416f6b4141416741494a4141416f6b4141416741494a4141416f6b4141416741494a4141416f6b4141416741494a4141416f6b4141416741494a0d0a204141416f6b4141416741494a4141416f6b4141416741494a4141416f6b4141416741494a4141416f6b4141416741494a4141416f6b4141416741494a4141416f6b4141416741494a41410d0a20416f6b4141416741494a4141416f6b4141416741494a4141416f6b4141416741494a4141416f6b4141416741494a4141416f6b4141416741494a4141416f6b4141416741494a4141416f0d0a206b4141416741494a4141416f6b4141416741494a4141416f6b4141416741494a4141416f6b4141416741494a4141416f6b4141416741494a4141416f6b4141416741494a4141416f6b410d0a2041416741494a4141416f6b4141416741494a4141416f6b4141416741494a4141416f6b4141416741494a4141416f6b4141416741494a4141416f6b4141416741494a4141416f6b4141410d0a206741494a4141416f6b4141416741494a4141416f6b4141416741494a4141416f6b4141416741494a4141416f30503848464536744836477436734941414141415355564f524b354359490d0a20493d0d0a582d534f4349414c50524f46494c453b545950453d4e455854434c4f55443b582d4e432d53434f50453d76322d7075626c69736865643a687474703a2f2f6c6f63616c686f73743a3138300d0a2039322f752f616c6963650d0a434c4f55443a616c69636540687474703a2f2f6c6f63616c686f73743a31383039320d0a454e443a56434152440d0a', 'Database:alice.vcf', 1796914579, '769e79334ee882f51b535d9580a362b5', 11286, 'alice');
INSERT INTO public.oc_cards VALUES (24, 4, '\x424547494e3a56434152440d0a56455253494f4e3a332e300d0a5549443a636172642d626f622d636f6e74616374732d3030320d0a464e3a436f6e74616374303032204578616d706c650d0a4e3a4578616d706c653b436f6e746163743030323b3b3b0d0a454d41494c3b545950453d574f524b3a63303032406578616d706c652e6f72670d0a54454c3b545950453d43454c4c3a2b343933303030303030320d0a454e443a56434152440d0a', 'card-002.vcf', 1796914591, '4414ff3c57d0dcacf0cfaa52d6389d1e', 173, 'card-bob-contacts-002');
INSERT INTO public.oc_cards VALUES (3, 1, '\x424547494e3a56434152440d0a56455253494f4e3a332e300d0a50524f4449443a2d2f2f53616272652f2f536162726520564f626a65637420342e352e362f2f454e0d0a5549443a626f620d0a464e3b582d4e432d53434f50453d76322d6665646572617465643a426f620d0a4e3b582d4e432d53434f50453d76322d6665646572617465643a426f623b3b3b3b0d0a454d41494c3b545950453d4f544845523b582d4e432d53434f50453d76322d6665646572617465643a626f62406578616d706c652e6f72670d0a50484f544f3b454e434f44494e473d623b545950453d696d6167652f706e673b303d76322d6665646572617465643a6956424f5277304b47676f414141414e5355684555674141416741410d0a20414149414341594141414430654e5436414141414358424957584d41414137454141414f784147564b773462414141624a306c45515652346e4f33642b592f63393333663866664d37480d0a20326650485a35557852467961526b57624a7379616e6c3230317478613652706766516f67574b2f745a2f703042526f476e526f456a6a744842737849376a4a4a616c784c4a6b53625a4f0d0a2069694c462b316a756b6e7566632f55487451496332496f74617a37666d663038486741686952627765677567364b646d6437355457747463626759416b4a567930516341414f6b4a41410d0a2044496b4141416741774a414144496b4141416741774a414144496b4141416741774a414144496b4141416741774a414144496b4141416741774a414144496b4141416741774a414144490d0a206b4141416741774a414144496b4141416741774a414144496b4141416741774a414144496b4141416741774a414144496b4141416741774a414144496b4141416741774a414144496b410d0a2041416741774a414144496b4141416741774a414144496b4141416741774a414144496b4141416741774a414144496b4141416741774a414144496b4141416741774a414144496b4141410d0a206741774a414144496b4141416741774a414144496b4141416741774a414144496b4141416741774a414144496b4141416741774a414144496b4141416741774a414144496b41414167410d0a20774a414144496b4141416741774a414144496b4141416741774a414144496b4141416741774a414144496b4141416741774a414144496b4141416741774a414144496b4141416741774a0d0a20414144496b4141416741774a414144496b4141416741774a414144496b4141416741774a414144496b4141416741774a414144496b4141416741774a414144496b4141416741774a41410d0a2044496b4141416741774a414144496b4141416741774a414144496b4141416741774a414144496b4141416741774a414144496b4141416741774a414144496b4141416741774a414144490d0a206b4141416741774a414144496b4141416741774a414144496b4141416741774a414144496b4141416741774a414144496b4141416741774a414144496b4141416741774a414144496b410d0a2041416741774a414144496b4141416741774a414144496b4141416741774a414144496b4141416741774a414144496b4141416741774a414144496b4141416741774a414144496b4141410d0a206741774a414144496b4141416741774a414144496b4141416741774a414144496b4141416741774a414144496b4141416741774a414144496b4141416741774a414144496b41414167410d0a20774a414144496b4141416741774a414144496b4141416741774a414144496b4141416741774a414144496b4141416741774a414144496b4141416741774a414144496b4141416741774a0d0a20414144496b4141416741774a414144496b4141416741774a414144496b4141416741774a414144496b4141416741774a414144496b4141416741774a414144496b4141416741774a41410d0a2044496b4141416741774a414144495546665242304152566a5957342b6c587631333047636d555375556f6c534a4b555935537152546c556a6b716c61346f6c797052715852467056794a0d0a20376b7050644664366f7175724f376f72506448543152753933663352323930587664333930646654487a31646655582f6f774166456746416c6d723161697973334372366a4935544c6c0d0a2064696f4763772b6e7548597142334d416237526d4f6f667953472b305a6a71483830526762476f3676535866535a774b39424141432f746b616a486d74624b374732746649722f3536420d0a2033714559475269503063484a6d4269656a76476864332f306450556d764254346877674134454f3173623057473974726357767836692f382f48442f57457950376f2b70306633762f6e0d0a20466b6635524c7667304a69694941674352574e35646964584d7033726e315a6b524564465736596e70304e76614e4834795a79634d7850546f54705367566643586b5177414168616a560d0a206133487a377557346566647976487a6832656a74376f755a79534e78634f7034484a792b7835634d6f4d5545414e415774717462636648573262683436327955793557596d546763522f0d0a2061656a434e3754305a337061666f383244584b6131744c6a654c50674a53753774364f373731334238576651612f6871354b64787a5a63322b636d4430542b385950466e304f374270650d0a2041514461577131656a664d3358342f7a4e312b507361477075502f67773346382f7750656267692f4a6138416b435776414853323375372b654f447749334871344d4f2b5677412b494f0d0a202f424154724f646e557a586a722f545079765a2f35542f507a696a364e5772785a39456e516341514230724770744a3134362f30783838322f2f63377839343557697a34474f496743410d0a206a72653576523750767636392b504d582f6969573168654b5067633667674141646f3235706576787265662b5737782b2b595769543447324a77434158615852714d667a352f346d76760d0a202f536e3852326461766f63364274435142675637702b35324a382b2f6e2f4873767264346f2b42647153414142327264574e70666a4f382f386a357061754658304b74423042414f78710d0a204f3758742b50354c6678493346363855665171304651454137487131656a562b38504933342f625339614a506762596841494173314f71312b4d48502f6a52574e7534576651713042510d0a2045415a474f3775685866662f6d62556131744633304b4645344141466c5a3356694b5a31372f6274466e514f463847694330304f7a6b30546831364f47697a3469496947616a4559316d0d0a205052724e7872732f47752f2b73566266695a336164757a5574714e61335837767a7a6433316d4e3961335658506d662f3875317a636662617a2b4b2b4177385666516f555267424143770d0a2033324463664271654e466e2f466271646132593331374c54613256324e31597a6d5731752f4538767164574670666950577431614c502b38422b2b765950342b443038526a73485337360d0a2046436945414144655633645862347831396362593447544578432f2b623756364e6536737a735874706576762f6c692b486c73376d3855632b687571316e62697832392b507a372f30440d0a20654b5067554b4951434144367972306831377877374533724544372f3363387362647544702f4961374d767832336c36354873396b73384d4c336433582b51747934657a6c6d4a6734580d0a2066516f6b4a7743414439586f7745534d487036496a78782b4e4c61726d33466c2f6e7963752f354b323734482f3664762f7a436565757a66464830474a436341674a627037653650457a0d0a204f6e3438544d365668635734697a3131364f437a64656a327039702b6a54336e4e6e5a5336757a4c386468365a504648304b4a4f56746745415334304e5438636e377668432f2f7a762f0d0a204965342f394568557970576954337250613565654c2f6f455345344141456e31647666485979632f4739393434742f487358326e696a346e49694c6d6c7137487773724e6f732b4170410d0a20514155496a4276704834394f6d7678704e6e6e6f7165377436697a346c7a313138702b6752495367414168547136393737343269662b585579507a685236783856625a365065714264360d0a204136516b414944434466594e7835632f396763784d336d6b734274326174747862654643596675516d674141326b4a587054752b384e4676784b4539785830332f7058353834567451320d0a206f43414767623556496c6e6a7a395645794e3743746b33797341354551414147326c557137455a782f3665765431444354663374725a6a44757263386c336f51674341476737673733440d0a2038656e5458796c6b65323778576947376b4a6f41414e72537a4d53524f4c4c335a504c647553554251423445414e4332506e37765a364b726b76614a3551737274354c7551564545414e0d0a204332427674473472364444796664584e7463627176504b6f425745514241573776767745504a4e78665835704e76516d6f4341476872772f316a4d5474354e4f6e6d79735a69306a306f0d0a2067674141327436394238346b3356766258456d3642305551414544626d356b34457156534b646e652b7059415950635441454462362b6e716a616d522f636e324e725a586b32314255510d0a20514130424653666c4451646e557232525955525141414857467165472b794c5146414467514130424647427365546265335574704e7451564545414e4152526762476b33306a594c31520d0a2053374944525249415145636f6c796f78324465635a4b76526143545a6753494a414b426a394854314a646c704e4f744a647142494167446f474e32566e695137705a4c6647746e392f430d0a206f484f6b5a33563365536e613579326b386768434949414b426a64435636426143532b434f496f516743414f67596a5761616238377a436741354541424178366a5830377739723775720d0a204e386b4f46456b414142326a5671386d32556e31646b4d6f6b6741414f6b61746b535941426e6f46414c75664141413678756232657049647277435141774541644952477378456232320d0a20744a746f623652705073514a4545414e4152317264576b6d314e4445386e32344b6943414367493678754c69585a715a5337596d78774b736b5746456b4141423168596556576b7033780d0a2034656c6b6e7a6f495252494151456559583771525a4764715a462b53485369614141413677767a797a53513773354e486b75784130515141305061573168646963366631627745736c380d0a207578662b4a7779336567485167416f4f31646d6e7372796337657351504a506e495969695941674c5a334d564541484a712b4a386b4f74414d42414c5331786258355746706261506c4f0d0a207556794a592f736661506b4f74417342414c5331317934396e32546e30505139306466646e32514c326f4541414e725778765a71764450335a704b74653266504a4e6d4264694541674c0d0a2062317973586e6f74466f7448786e624767795a696550746e7748326f6b41414e72536e6457354f4876745a306d32486a7232524a4964614363434147684c5033377a2b3946734e6c752b0d0a204d7a59344755663333746679485767334167426f4f7a2b2f2b4f4e6b542f37373644326653724944375559414147336c2b70324c38664b465a354e737a5534656a534e375469625a676e0d0a20596a414943327362782b4a35352b3964744a58767276716e54464a30393973655537304b3636696a3441494f4c64352f312f3736642f484e76567253523744783137496f623752354e730d0a205154735341454468377137656a7239343659396a6132637a7964374d354a4534666553784a46765172675141554b684c6332666a6d64652f473756364e636e65514e39776650723056350d0a204e735154735441454168646d7262385a4f332f69724f3333677432576135584937506e486e4b4933386842414351574b505a6948505866683476585867327471747058764b50694369560d0a20537648706a33776c396f7a4f4a7475456469594167435371746531342b3861723864726c46324a39617a58352f754f6e766868485050414833694d41674a61367558676c33726e3552720d0a20787a3638316b582b662f2b783639397a4e78372b794468577844757849417749647171376f5a742b35656a6d734c462b5071776f585932746b6f374a5a7971527950332f2b6c4f44467a0d0a20757241626f46304a414f414471395a33596e4674507536757a7366433873325958373452532b7433696a347249694b36753372697332652b466a4f5452346f2b426471534141422b71560d0a2071394774765672646971627354577a6b5a73624b2f472b74613750315932466d4e6c63796b32437668612f71396a624841796e6a7a7a657a452b4e4658304b64433242414330304e58350d0a20432f486e4c2f7852305766385573316f52724d5a305777326f74366f523731526933716a467256364e585a7132306b657839734b4a77383847492b642f467855796e3537672f666a33780d0a20426f6f63326439646a6357532f366a43774d394137464a2b2f3751687a6163364c6f5536416a434143676f35584c35586a6730435078344c48486f377653552f513530444545414e43780d0a204475303545592b6565444a474273614c506755366a6741414f6b71705649706a2b3037466d614f66694c4642332b51484835514141447043662b3967484e2f2f514a77362b4e455936760d0a204d787676446245674241323671554b334667366e69636d4430644279615052616c554b766f6b32445545414e42574276754734384455735467776454786d4a67354856365737364a4e670d0a20567849415147464b70564b4d44553746394f6a2b6d4236646954316a4d37367544346b49414b41772f2b724a2f786a64586231466e77465a4b686439414a437671777676784d724759740d0a20466e514a61384167415535756c5876783052373335777a3854776e706763336864544933746a656e522f6a41784d4648776437473443414368637462595463347658596d3778326e732f0d0a204e395133456a4f5452324a32366d6a4d5442794a486c387167412b564141446130747257537079372f6b7163752f354b6c45716c6d42725a4877656e6a3863392b782b49776236526f730d0a202b446a696341674c625862445a6a66766c477a432f66694a664f5078503778672f4750544d6669534e375433722b503378414167446f4f4c63577238617478617678334e6d2f6a4550540d0a204a2b4c557759646a7a3968733057644252784541514d6571315776787a713033343531626238626573514e783575676e3473445573614c50676f3467414942645957377057767a6c79390d0a202b4d386148704f48336b735469323735524842385037384277415946645a584a7550483733326e666a66662f6466347372747434732b4239715741414232705a574e786669726e2f2b660d0a202b4f35502f326373723938702b68786f4f774941324e56754c56364e627a3333682f484b7865656932577757665136304464384441433355337a4d5949774e6a525a2f784b7a576a47630d0a20336d757a38617a5562554737576f31327452613953695774754f65714e6539496b66696e716a48692b652f3146636d5438666e7a6e7a657a48594e317a305356413441514174644844360d0a20654478782f35654c50754d44717a66715561317478315a31497a5a334e6d4a725a794d32746c5a6a6257736c317264575932566a4d56593246715065714256393671396c66766c47664f0d0a2075352f78722f36434e66385734427369634167462b7055713545705763672b6e6f47596d7a77562f393961317372736268364f2b3673336f343771334e78652b6c36624f3173704476300d0a204e37426433596f662f4f7850343747546e347454427838752b68776f6a414141666d744466534d78314463534236667665652f6e566a655834756264793348397a71573463656453374e0d0a20533243377a77467a57627a586a753741396962584d35487233334d305766413455514145424c4450655078664473574e77372b3241306d34323463666479584a70374b79374f6e5931710d0a206261666f387949693472584c4c30536a32596a48546e367536464d674f514541744679705649375a79614d784f336b30506e4866352b505333467678787055585932486c5674476e78520d0a207458586f787971657956414c496a4149436b4b7557754f4c372f6754692b2f3447347458673158723777624e78617646726f54613964666945472b34626a2f6b4f5046486f48704f51350d0a2041454268396f30666a482f38794c2b494c7a37382b7a45364f46486f4c632b662b3575344f6e2b2b304273674a51454146473532386d6838375a502f4e683438396e68687a2b39764e700d0a207678394776666964584e70554c3249545542414c534663716b5344782f2f56507a756f2f3879426e714843726d685774754a483737795a39466f376f3448494d48374551424157396b7a0d0a204f6874505066617659334a6b62794837437975333471587a7a78617944536b4a414b44743950634f785a632f3973396a616d5266496675765858342b37717a4f4662494e715167416f430d0a203331645058476c7a3732427a4531756a2f356472505a6a4c39393433764a6479456c41514330725a367533766a79772f38735267636e6b322f66575a6d4c387a64665337344c715167410d0a206f4b3131642f584735782f3670394854335a74382b2b587a7a2f71475148597441514330765a474238586a793946504a33794b34747255533536362f6d6e515455684541514565596e540d0a2077614478782b4e506e754731642b6d6e775455684141514d64342b50696e5972682f4c4f6e6d38767264754c627754744a4e534545414142326a5575364b782b2f2f55764c64633964660d0a205362344a72535941674934794d334534446b34665437703562654764714e626234794f4d34634d694149434f383943784a354c753152753175487a37584e4a4e6144554241485363715a0d0a20463963574471614e4c4e712f4d586b75354271776b416f434f6c666b66417a6275586b2b354271776b416f43504e5442784a2b716d4232395774574669356c577750576b3041414233720d0a20324c35545366666d4671386d33594e574567424178306f64414434686b4e31454141416461334a6b582f52307066754d67447372416f446451774141485733762b49466b5738736264360d0a205065384f464137413443414f686f6538634f4a7474714e70757874726d556241396153514141485731795a472f537664584e3561523730436f43414f686f49774e705078786f315373410d0a2037424943414f686f6733306a5553366e2b36317359337374325261306b6741414f6c6f70536a48554e3570736232746e49396b57744a4941414470656233646673713374366c61794c570d0a20676c41514230764b354b54374b743765706d7369316f4a514541644c7975536e6579725671396d6d774c576b6b41414232764f3245414e4a6f65424d5475494143416a706679365879650d0a20424d6875495143416a6c64767048745a7674466f4a4e754356684941514d65723157764a746b716c5572497461435542414853386c4e2b596c2f4b685139424b666955444857397a5a7a0d0a20335a56726c5553625946725351416749375762446153507034333554734f6f4a5545414e445231725a576f396c734a74767253666a555157676c415142307450577474422f503239736c0d0a20414e67644241445130653675336b3636313950646e335150576b55414142337439764b4e7048754466634e4a3936425642414451306559544238435141474358454142417839726357590d0a202b317a5a576b6d344e3949306e336f465545414e437872733566534c34354f6a695a66424e6151514141486576533346744a392f703742364f6e717a66704a72534b41414136306b35740d0a204f323475586b36364f5434346c585150576b6b414142337030747a5a354a2f4d4e7a57364c2b6b65744a49414144725336316465544c34355054715466424e6152514141486566476e550d0a207578744c61516648665036477a7954576756415142306e4e6375763542386332786f4d76703642704c7651717349414b436a334c68374b613766755a68386433627961504a4e614355420d0a204148534d5a6a546a4a322f3964534862427961504662494c72534941674937783174576646664b312f3937757674672f63536a354c725353414141367773724759767a303761634c32540d0a2036383539346f6c66783279653769567a54513968724e526a7a393672656a577438705a502f6f766c4f4637454972435143673762333439744f7873484b726b4f33682f7447596d5468630d0a20794461306b67414132747135363638553872612f2f2b2f6b6759634b32345a574567424132376f36667a372b3773322f4b47792f5575364b45374e6e43747548566849415146753674580d0a20673166766a716e30577a32537a73686e73506e496d2b3776374339714756756f6f2b414f447675377077495837347972656956713856646b4f35584937546878387262423961545141410d0a2062655856537a2b4a46382f2f714e442f386f2b494f446e3755417a3244526436413753534141446177756232576a7a377876666932734937525a385333563039386444784a346f2b41310d0a20704b41414346616b597a7a6c35394f56363638457a73564c654c50696369496834382b7269762f625072435143674d4a666d336f715833336b326c7462754648334b65796147702b4d6a0d0a20687838702b67786f4f5145414a465772562b50437a64666a6a53737678744a362b2f7766663052457156534b4a2b372f7373662b6b67554241435278612f4671584c6a35656c79634f780d0a207656576a4750395032486e446e36695a676132562f30475a434541414261596d746e49323475586f6c72432b2f457459554c7362577a5766524a3732765032477838394e696e696a34440d0a206b68454177472b7457742b4a70625746754c4e364f78615762386238386f323265336e2f2f665431394d65547037386170564b7036464d6747514541764b396176526f3774613359726d0d0a20374678765a6162473676782f7232617178744c736671356e4b7362697a4732745a4b3057642b594f56794f543737344e646a73472b6b36464d674b5145414c58543539726e43507358750d0a204e394f4d52724d5a7a57597a47733136314f7531714e5772556174586f39467346483163537a312b366f7578642b78413057644163674941576d69372b75352f4f644f65486a6e7836540d0a20677834384e2b794a50337567425a4f6e503073546839784c502b795a64584149447350486a736b2f4877386438702b67776f6c41414173764c496953666a394a475046333047464534410d0a2041466d6f6c4376787151642b4e3437744f3158304b64415742414377362f5831444d546e4876703637426d644c666f5561427343414e6a56446b77646a643935344a39455838394130610d0a20644157784541774b35554b5666696b524f666a7673502b57512f2b475545414c44726a41314e78704f6e6e3472786f656d69543447324a51434158614e53727354396878364a6a78352f0d0a204969706c763733422b2f4676434c4172484e357a627a78363732646975482b3036464f67497767416f4b4e4e444f2b4a7830352b4c76614e48797a36464f676f4167446f534b4f446b330d0a204836794d666a784d7a706f6b2b426a69514167493679662b4a51504844343054673464627a6f5536436a43514367375a584c35546936393152383550436a4d544738702b687a594663510d0a2041454462326a742b49493774505256483970373049422f346b416b416f4b314d6a38374573583333785a47393938564137314452353843754a514341516733324463652b38554f78662b0d0a204a677a4577636a63472b34614a506769774941434370346636783244742b4950614e48347839343465386278384b496743416c686a75483432786f616b594735794b7361484a47422b630d0a20697448427965697164426439476841434150675679715679564d7064555335586f6c4c70696b71704570564b4a53726c727169554b39486233522f3950595052337a7355417a324430640d0a2038372b502f2b656a4147656f63386968666158476c7463376c5a394245415146726c6f673841414e4954414143514951454141426b53414143514951454141426b5341414351495145410d0a2041426b53414143514951454141426b53414143514951454141426b53414143514951454141426b53414143514951454141426b53414143514951454141426b53414143514951454141420d0a206b53414143514951454141426b53414143514951454141426b53414143514951454141426b53414143514951454141426b53414143514951454141426b53414143514951454141426b530d0a20414143514951454141426b53414143514951454141426b53414143514951454141426b53414143514951454141426b53414143514951454141426b53414143514951454141426b5341410d0a2043514951454141426b53414143514951454141426b53414143514951454141426b53414143514951454141426b53414143514951454141426b53414143514951454141426b53414143510d0a204951454141426b53414143514951454141426b53414143514951454141426b53414143514951454141426b53414143514951454141426b53414143514951454141426b534141435149510d0a20454141426b53414143514951454141426b53414143514951454141426b53414143514951454141426b53414143514951454141426b53414143514951454141426b5341414351495145410d0a2041426b53414143514951454141426b53414143514951454141426b53414143514951454141426b53414143514951454141426b53414143514951454141426b53414143514951454141420d0a206b53414143514951454141426b53414143514951454141426b53414143514951454141426b53414143514951454141426b53414143514951454141426b53414143514951454141426b530d0a20414143514951454141426b53414143514951454141426b53414143514951454141426b53414143514951454141426b53414143514951454141426b53414143514951454141426b5341410d0a2043514951454141426b53414143514951454141426b53414143514951454141426b53414143514951454141426b53414143514951454141426b53414143514951454141426b53414143510d0a204951454141426b53414143514951454141426b53414143514951454141426b53414143514951454141426b53414143514951454141426b53414143514951454141426b534141435149510d0a20454141426b53414143514951454141426b53414143514951454141426b53414143514951454141426b53414143514951454141426b53414143514951454141426e36762f6f66752b63780d0a206a5033524141414141456c46546b5375516d43430d0a582d534f4349414c50524f46494c453b545950453d4e455854434c4f55443b582d4e432d53434f50453d76322d7075626c69736865643a687474703a2f2f6c6f63616c686f73743a3138300d0a2039322f752f626f620d0a434c4f55443a626f6240687474703a2f2f6c6f63616c686f73743a31383039320d0a454e443a56434152440d0a', 'Database:bob.vcf', 1796914579, '0cc8b3a7eb3a81d98c60f2db28928f40', 10137, 'bob');
INSERT INTO public.oc_cards VALUES (25, 4, '\x424547494e3a56434152440d0a56455253494f4e3a332e300d0a5549443a636172642d626f622d636f6e74616374732d3030330d0a464e3a436f6e74616374303033204578616d706c650d0a4e3a4578616d706c653b436f6e746163743030333b3b3b0d0a454d41494c3b545950453d574f524b3a63303033406578616d706c652e6f72670d0a54454c3b545950453d43454c4c3a2b343933303030303030330d0a454e443a56434152440d0a', 'card-003.vcf', 1796914592, 'd2d2bf08b2a17f2f0d604c534b446bc6', 173, 'card-bob-contacts-003');
INSERT INTO public.oc_cards VALUES (4, 1, '\x424547494e3a56434152440d0a56455253494f4e3a332e300d0a50524f4449443a2d2f2f53616272652f2f536162726520564f626a65637420342e352e362f2f454e0d0a5549443a6361726f6c0d0a464e3b582d4e432d53434f50453d76322d6665646572617465643a4361726f6c0d0a4e3b582d4e432d53434f50453d76322d6665646572617465643a4361726f6c3b3b3b3b0d0a454d41494c3b545950453d4f544845523b582d4e432d53434f50453d76322d6665646572617465643a6361726f6c406578616d706c652e6f72670d0a50484f544f3b454e434f44494e473d623b545950453d696d6167652f706e673b303d76322d6665646572617465643a6956424f5277304b47676f414141414e5355684555674141416741410d0a20414149414341594141414430654e5436414141414358424957584d41414137454141414f784147564b773462414141654c456c45515652346e4f33646437436c39316e593865653032390d0a20767533584a335639765556723269476f786c6b4a487467444845594d554632346c44516c7a6f775537494143454a4d7a695a69514d68347841674748417362434d635332426b5149714c0d0a20624d7557724c6271563976373775313736376e6e3541394a52754f6f624c6e37767665387638396e52724d616536546e47592f7650642f7a6538393733744c4238646c6d4141424a4b650d0a206539414143515051454141416b53414143514941454141416b53414143514941454141416b53414143514941454141416b53414143514941454141416b53414143514941454141416b530d0a20414143514941454141416b53414143514941454141416b53414143514941454141416b53414143514941454141416b53414143514941454141416b53414143514941454141416b5341410d0a2043514941454141416b53414143514941454141416b53414143514941454141416b53414143514941454141416b53414143514941454141416b53414143514941454141416b53414143510d0a204941454141416b53414143514941454141416b53414143514941454141416b53414143514941454141416b53414143514941454141416b53414143514941454141416b534141435149410d0a20454141416b53414143514941454141416b53414143514941454141416b53414143514941454141416b53414143514941454141416b53414143514941454141416b5341414351494145410d0a2041416b53414143514941454141416b53414143514941454141416b53414143514941454141416b53414143514941454141416b53414143514941454141416b53414143514941454141410d0a206b53414143514941454141416b53414143514941454141416b53414143514941454141416b53414143514941454141416b53414143514941454141416b53414143514941454141416b530d0a20414143514941454141416b53414143514941454141416b53414143514941454141416b53414143514941454141416b53414143514941454141416b53414143514941454141416b5341410d0a2043514941454141416b53414143514941454141416b53414143514941454141416b53414143514941454141416b53414143514941454141416b53414143514941454141416b53414143510d0a204941454141416b53414143514941454141416b53414143514941454141416b53414143514941454141416b53414143514941454141416b53414143514941454141416b534141435149410d0a20454141416b53414143514941454141416b53414143514941454141416b53414143514941454141416b53414143514941454141416b53414143514941454141416b5341414351494145410d0a2041416b53414143514941454141416b53414143514941454141416b53414143514941454141416b53414143514941454141416b53414143514941454141416b53414143514941454141410d0a206b53414143516f4772654377444c573733526a4e4870656f776358346978365955596d61342f392b667868526964727366555844336d3638325958327a45776d497a357576502f376e590d0a20694956364d30716c6946716c464c564b4f577156556c517270616956793946576665377665397172306439526a66374f352f3771362f7a3776782f6f717362716e72596f6c2f4c2b58770d0a20474b527741417364694d4f44672b463774475a6d505038332f7447706d4a50614f7a635742385070724e5a6d36375663716c574e76584675763632324e396633757348326950646633740d0a20735747675062594d646b5a2f7031396a6343704b4238646e382f764a426e4b786433517574682b59696b66335463583241315078354d487057466873354c33574b566e563078626e722b0d0a20324b6339643078666c7275754b384e56327865624454715147384367454143586a383450483432764234504c78764d7262766e3472786d5872654b353152626456796e4c2b324b3637610d0a20314264586265794e797a6632526e64624a652b3159466b524146424145374f4c3866556459334876384868386258677352716358386c3470562b56534b633566327856586275714c717a0d0a206631786c57622b714b6e585243514e674541425445365859387662443861662f76455344793662796f614f563633582b367135564a6374626b76586e7665696e6a742b537469545739620d0a203369744235675141744c443578575a3836616e5275505052492f48315a38646a736548482b5652634d4e51644e35322f4d6c35372f6f6f345a33566e337574414a675141744b444844680d0a20795076336a7763507a4e34794d784e566673362f6c5a4f32394e56377a35386a5878686f7348335746416f516b4161434666655759732f755162422b4b4233524e3572314a3431556f350d0a2076752b3867586a7a355776692b71333937697167634151414c484d4c69383334712b314834302b2b635342324870334a6535306b7265357469782b39596b33382b4e56726e51705147410d0a2049416c716c366f786d6676763951664f4a722b2b50593862512f78623963644e544b38634f5872593633583773754e6779303537304f6e425942414d7651337a34784572397a393537590d0a204e7a61623979713868484b70464b2f62746a4a2b386f5a31636546516439377277436b52414c434d504c52334b76374c332b364b3766756e386c36464533543754312f684e49435735470d0a2049574c414f484a2b666a5033397856397a3935456a6571334153586e506543692f2b7443774241446d372f63484438562f2f626e63636e31764d6578564f30727476574a2f33436e444b0d0a204241446b5a4e2f59585079487639775233396f316e7663716e494b724e7658465a527436386c344454706b41674977316d784733335838776676656550544737304a70503443506950540d0a20643639303972457743516f62487065767a4b3535364a2b335a3631392f4b747133746a75753339756539427077574151415a65576a765a487a6b396d6669364e5238337174776d727a370d0a207077674541475467542b3837474c397a3932345036796d416a5373373476753372637837445468744167444f6f4b6d35786669314f34626a53302b4e3572304b532b546431362b506b750d0a20634355414143414d36517735507a38544f3350526e445236627a586f556c737271334c643530366171383134416c495144674442672b4d684d2f63397354635867796e6576394862564b0d0a2039485a556f6c5970526131536a6d7135464e56794b5259576d7a4658623852637652487a69343259727a64697274364d5a7250314c6f6538383770315566565951417043414d415365320d0a2044335a507a695a35364b71626c36337173736d64364f616d786431526c62426a746a66583937724f3172697a56396262476d747933364f36725232316d4e796b6d2b4c733757473346730d0a206169474f544d374830616d464f444c31334a3948702b5a6a3537485a32484630656c6e644a746e585759306676574a4e336d76416b6845417349532b2b5068492f4e726e68324e6863660d0a206d38634a327367633561584c532b4f79355a33784f58624f694a38395a307857423362636e6e6446544c735747672f57572f5372665a664f374c6b7034354d683350484a364f34534d7a0d0a2038656a2b715467304d62666b75357949743333505548545579726e4d686a50427734426769667a6c6f30666a312b39347475574f7474757135626879593239637437552f726a3937494d0d0a203564335a6e335371396f333968636648506e5248787231305138734873696b3973714f327156754f4d4456305a66522b574d7a344b7343414259416c39386643542b376565656955614c0d0a2076506833314d7078347a6b4438514d58444d5a727a68316f365865327534374e786c6547782b4b6570306269346231545a795441336e377475766a5a4839693035503965794a4d41674e0d0a204e307a314f6a385a48626e32364a652f77763264415462376c6954667a6768594d742f614c2f636b616e362f476c7030666a37696448347073374a35626b556b7931556f37502f6373720d0a20596e5850306c38476754774a4144674e5878306569312f36374e4e52583862582f47755663727a70306c58786a36385a69724e584c652f6a2f61553050642b4965353461696273654f780d0a2062663244462b796f48324931657369582f7a7871314c7642336b547744414b5870673932523838464e504c4e73502f485733562b4b745636324e5736385a4f694d66346d736c347a50310d0a202b4a7648522b4b76487a7361442b365a504f462f726c51717857662b2b575778635558484764774f3869454134425473485a324c392f7a526f7a4578732f7875396174567976486a56360d0a202b4e3939363450766f3733656a7a336661507a38586e486a6f53647a78384a4936387976633033487a6859507a4874357962305761514c5145414a326c71626a48652b306662593965780d0a206d6278582b662f63637647712b4d424e47324e7458317665717978376a57624531353864693739343645683835656e52714c2f454a59492f2f6965587872613158546c734232656574770d0a2064774568724e69482f39463838737578662f7a594f643863753362496e763264795839796f746f31794b7550476367626a786e4945344f7255516e336e67554e7a2b37634d784f7230510d0a2045632f39643137384b54496e414841532f744e64752b4c50376a2b593978726655533656346a3033726f2f336665384758314737424259576d3348585938666955393836474c3977382b0d0a206134596d4e763369764247534d41344154642b636a522b50553768764e65347a764f577445522f2b374e3538516c363376795867566f5153344277416e594f7a6f58763358587a727a580d0a202b4934335872497150764b47725957386c782f4968674341563146764e4f4e585076644d7a4d77763572314b564d756c2b4e6d624e386450584c30323731574146696341344656382f450d0a2074373437454455336d7645514f6474666a6f57382b4c7938397958526f346651494158734839757962694531382f6b50636173574767497a3732746d32786161557670414757686743410d0a206c7a4539333468662f667877376b2f33327a625548522f37695732784d76467638774f576c6743416c2f48784c2b324e77362f795458466e32735872652b4b336237306765746f3968680d0a205a59576a354344432f683663505463647533387233662f35494e587679424d38634a414c7945332f7a436a6d6a6b6550532f626167376676765743364b377a59732f63475934415944760d0a2063767544682b505266666c39366e2f44696f373432453973382b49506e4645434146356b664b59652f2b326550626e4e5839465669392b35395149662b41504f4f4145414c2f494858390d0a20326632794e2b71355679665053743538654767665a6335674e7045514477764d4f54382f485a62782f4b6266364862396b536c323377766635414e675141504f2f3376376f763575754e0d0a205847612f396171313865624c562b6379473069544149434932446332462f2f6e6f534f357a4e3632746a742b2f76576263356b4e70457341514554386a792f766a6356473972663964640d0a20517138652f66636d35557936584d5a774e704577416b6239657832666a43396d4f357a50374631322b4f7a6237664838694241434235663372666756792b372f2b4773776463397764790d0a20497742493276684d5066377130614f5a7a2b3173713852483372673138376b414c7841414a4f335076333034356e4c3435502f3762396f59513331746d6338466549454149466e31526a0d0a204d2b66582f32392f326675365972336e725632737a6e417279594143425a583378384a49354f5a662b3433312b346558503430442b514e774641736d37375a7661502b333364747056780d0a203965612b7a4f634366446342514a4b476a387a455977657966654a667556534b39392b304d644f5a41433948414a436b76387a686b2f39767647525662484c505037424d4341435330320d0a2078473572662b5663716c654e2f33627368304a7341724551416b3537366434356c2f2b4f2b4e6c367a796d463967575245414a4f664f5237492f2f6e2f48746573796e776e77536751410d0a20535a6c5a614d51395434316b4f764f36726631787a75724f5447634376426f4251464c754852364c32595673762f6e76486464353977387350774b4170487a353664464d3532305936490d0a206a72742f5a6e4f685067524167416b74467352747737504a377054452f3741355972415541794874343346574d7a43356e4e4b35644b38634f5843514267655249414a4f504c7a3252370d0a202f482f444f66327871716557365579414579554153456257312f3966662b466770764d41546f594149416d484a755a6a7839475a7a4f62564b75563437666b724d707348634c494541450d0a206c34594d396b70764e754f4b632f757473716d6334454f426b43674351387547636930336e667632316c70764d415470594149416b505a6e304363505a4170764d41547059416f50416d0d0a205a68637a7666352f34627165574e46567a577765774b6b514142526531752f2b2f38453533763044793538416f5043797676352f375a612b544f63426e416f42514f46745033413873310d0a206d31536a6b7558742b5432547941557955414b4c786e446b396e4e75766939643152713551796d7764777167514168585a6f636a346d5a2b755a7a6274796b2b4e2f6f44554941416f740d0a207933662f455247586258443844375147415543685a523041467778315a7a6f503446514a414172743663505a33662b2f71716374427273392f51396f44514b41517376794247446255460d0a20646d7377424f6c7743673050614d7a6d5932362f77316a762b42316945414b4b796a55777578734e6a49624e376d7759374d5a6747634c674641596530666e38743033745a566e5a6e4f0d0a20417a6764416f44434f706878414778654b514341316945414b4b77735477425739625246563573664a3642312b493146595230636e383973316c422f5732617a414a6143414b4377736a0d0a207742474f70727a32775777464951414254576b636e7354674457395173416f4c554941417072664361376877414e39626b45414c5157415542685a526b414b3330464d4e4269424143460d0a204e4c76517950524c67465a304351436774516741436d6c384e7274332f7845524b3771716d6334444f46304367454c4b3876672f77676b4130486f45414955306b5845413948593641510d0a204261697743676b4359797641545156693148705a545a4f49416c4951416f704c6c364d374e5a585732567a4759424c4255425143466c655165415a774141726368764c67717076706a640d0a204355426e7a516b4130486f45414957306b47454174465839474147747832387543696e4c5377415650305641432f4b7269304c4b38675367556e594c414e4236424143466c4f566e41430d0a206f6c415143304867464149545843435144414b78454146464b5737386f626a657869413243704341414b715a7268562f4d744e67554130486f45414956557a66425950734d62446743570d0a206a4143676b476f5a3370765863414941744341425143466c65514b513553324841457446414642495758344759475a684d624e5a4145744641464249575a34417a4d7a374541445165670d0a205141686453653466667a4f774541577045416f4a42364f374a3751703854414b41564351414b7161656a6d746d7352724d5a307949416144454367454c71792f414549434a69624759680d0a2030336b41703073415545693937646d64414552456a4d2f554d353048634c6f454149585532356c744149784e437743677451674143716c536975696f5a58635a594854614a51436774510d0a2067414369764c7a7745636e707a506242624155684141464e624b376c706d7377354e4341436774516741436d744e5831746d73357741414b3147414642596133757a4377416e414543720d0a20455141553174712b3973786d375232647a57775777464951414254576d677850414b626e4632506b75447342674e5968414369734c414d67496d4c3369464d416f4855494141707262590d0a205966416f7949324f3079414e424342414346746261764c63716c556d627a6e6a30796b396b73674e4d6c4143697361726b5547315a6b393048417077354e5a7a594c3448514a414170740d0a203632426e5a724f65506e773873316b417030734155476862566d5558414f4d7a39546779355534416f445549414172743741774449434c6938514e546d6334444f46554367454c626b750d0a20456c67496949682f594b414b41314341414b4c65734165486a665a4b627a41453656414b44517574724b4d645366335a30416a783834487656474d374e35414b644b41464234463633720d0a207a6d7a57664c3052322f6537477742592f6751416858664a2b70354d35393233597a7a546551436e516742516542646e4841446632436b41674f565041464234467735315a2f7156774e0d0a207633543858782b63584d356747634367464134585855796e484f36757a75426c68734e4f4e7277303442674f564e414a43457243384433505055534b627a414536574143414a6c352f560d0a206d2b6d387277365075523051574e594541456d34626d742f70764f4f7a7933474e33644f5a446f5434475149414a4b7771716357577a4e2b4c73415874682f4e64423741795241414a4f0d0a20503672514f5a7a727637796447595757686b4f68506752416b416b6e486432646c6542706864574979376e2f5268514742354567416b3436704e765647745a50742f2b63382f644354540d0a206551416e536743516a4935714f6137492b4736412b3364507849366a4d356e4f42446752416f436b664e2f353258344f49434c694d773863796e776d774b73524143546c356773474d350d0a20393535794e485933726568774742355555416b4a52565062584d7678526f656e3478507674747077444138694941534d374e46325a2f4376444a62787949685558664441677348774b410d0a2035507a414253737a6e336e732b454a382f6d46334241444c687741674f617436616e4835786d7776413052452f4f47392b353043414d75474143424a623778345665597a4430334d75530d0a204d415744594541456c36773857726f724f746b766e63502f6a71766a672b76356a35584944764a674249556c64624f5736354b50735041343750314f4d50373932662b567941377959410d0a20534e615058626b6d6c376d66764f39673742715a7a57553277417345414d6d36594b67374c686a717a6e787566624552483731725a2b5a7a4156354d414a4330483774796253357a37390d0a207378486e63396469795832514152416f44457665486977656a74714f59792b364e3337597952347775357a415951414353746f31614f5737396e4b4a665a347a50312b4d3076374d786c0d0a204e6f414149486c767532596f6c31734349794c2b37314d6a6363636a52334f5a4461524e414a4338766f354b2f4b4f633767694969506974763934524f34374f35445966534a4d4167490d0a206834783358726f7132617a342f443745496a506e7a37307a4662393868674944734341434a69734c735750337a5a36747a6d377a67364537397878374f357a5166534977446765652b390d0a20635832303533514b45424878786365507865393965563975383447304341423433707265746e6a583965747a3365483376724c5839774d416d5241413843492f65634f36574e33626c750d0a20734f7633624873334876732b4f35376741556e774341462b6d6f6c7550394e32334d6459663659694e2b2b624e5078514f374a3350644179673241514466355532587249714c312f666b0d0a2075734e637652452f392b6b6e525142777867674165416b2f662f506d764665496d666e462b4e4274543853586e68374c65785767674151417649524c4e2f54457264666b387858424c7a0d0a205a666238532f2b75785438666d486a2b5339436c41774167426578767476326851625633626b765559306d7333346a5475666a592f393365356f4e5050654269674b415141766f3731610d0a20696c2f396f584f695643726c7655704552507a704e7737456832353749695a6d462f4e654253674141514376344c494e50664832612f4f2f465043432b33614d787a742b2f78456644670d0a20524f572b6e672b4b7844525867463834764e654f6366504249376c3945446530716c55727a7a756e5878303638394b36726c35584643416251574151416e594f657832586a332f336f300d0a205a756158312f48373573484f2b4d676274735a566d33727a5867566f4d5149415474446650546b53482f377a702f4e653479573936644c563861485862597956336257385677466168410d0a2043416b2f4462642b2b4a502f37362f727a5865456b64745571382f647168654e663136364b37725a4c334f693376304f523833447338466c6563315274625633586d765134734f5145410d0a204a3648526a506a51703536492b335975332b2f71372b2b73786a75755778647676577074394c514c67524e56627a546a346231543864586873626833654379476a307848524d5448336e0d0a205a4233484232663837627764495441484353786d6671385a342f32683737526d667a5875555664625a563469325872346c6272786d4b646633355075426f7558727930485238613964450d0a206648506e654479345a7a4b6d582b497a48674b416f684941634172326a382f462b7a3778574279646d7339376c5664564b70586932693139385a5972317352727a312b52374630446a570d0a2062454d30656d343645396b33482f376f6e343171364a6d4a6970762b6f2f4a77416f4b67454170326a3479457a38314a383846704f7a722f3469736c7a306431626a706d3072343358620d0a2056736131572f6f4b4851505438343359666d41714874777a47512f746e597848393032393544763856794d414b436f42414b6668345831543859482f2f586a4d4c6a54795875576b39620d0a2052583434617a2b2b5061726631787a5a612b574e2f666e76644b70327975336f776e44783250787738636a386350544d566a42342f48726d4f7a305779652f71383341554252435141340d0a205466632b4f78362f2b4f6b6e6f3937695839532f667141394c6a2b724e79356131784d587265754f6255506430565a5a586963453955597a646f2f4d786f366a4d2f48736b5a6c3439750d0a20684d37446736457a75507a55526a4356377358346f416f4b674541437942653466483470662f2f4f6d59713766655363444c715a524c735747675062594d6473626d77633759504e67520d0a2051333374736161334c5662333170623856734e366f786b544d2f55596d366e4834636e354f445478776c397a635768695067354f7a4d572b73626c597a446930424142464a51426769540d0a207930647a4a2b37732b6569716d3531766c4d774f6e6f624b74456632633165747372306474526a5a364f536e52554b3147746c4b4a614c6b5731556f707950506643586d3830593247780d0a20476658465a697730476c4666624d624d51694d6d5a756f784d56755079646e367372324d4967416f716d7265433042525848355762337a386e526647427a2f3152497763583868376e540d0a204e755a6e34785a755958343244656977436e784e4d4159516d64743659722f7565374c6f35314c6679424f69414e4167435732466b7232754d5033333178584c6d704c2b3956414636570d0a204149417a594756334c583733375266477264634d3562304b774573534148434756456f5250332f7a3576694e487a6b334f6d702b3149446c7857386c4f4d4e75755767776676386e4c340d0a20367a566e546b7651724164776741794d4235613772696b2f2f3030766a787139666d7651704152416741794578487252792f39494e6234722b2f2f554a334351433545774351736173330d0a203938576e2f746c6c38574e584f51304138694d414941656474584a382b4a597438664633586851584448586e76513651494145414f6270795932393834723258784b2f2b30446d7875720d0a20637437335741684167415741622b346157723472502f34764c347164656346523231705833494473424c4551437754485255792f472b37393051742f2f303566477536396448643773510d0a20414d34634151444c7a4742334c543734756f3178787765756a41392b2f796158426e4c55566931486a78436a6f44774f474a613565714d5a5839682b4c443535333446343576423033750d0a20735558715663696d7532394d6374467733475464745752486562414b4359424143306b43634f486f3837487a6b61662f3359735269624c76346a68374e534c70586973724e36347655580d0a20447362724c78794d6753355053716634424143306f4d566d784c33445933486e4930666979302b5078634a69492b2b56576b35665a7a5775337a6f51727a6c7649473434657944364f720d0a207a544a793043414672633948776a377473354876634f6a38573977324e786548492b373557577056716c48426574363436724e7666466a5766337836556265714e63796e7372794938410d0a206749495a506a4c7a584177384f786150374a754b2b58716170774f64625a573464483150584c6d704e36376332426558624f694a746f705866486942414941435732784750484e344f720d0a2062766e34704839302f463976315473665059624453627866717858394656692f5058647357326f65376e2f6c7a62485a74576445544a367a32384c414541695a6d656238515442342f480d0a207270475a32444d79473774485a32505079477a73485a31623170386c474f69737856422f57367a726234384e412b3278635756486246375a475a73484f324b77753562336574427942410d0a2041514552484e5a73536879666e594f7a6f6278343476784f6a30516f784f313250302b484e2f6a6b302f3935394e7a7a6469596245523834764e57466873527630456f3646634b6b56620d0a207452547431584a3031437252555374485a3630633365325636476d76526b39374a666f36716a48515659332b7a6d7173364b724679753561724f3674786171654e736633734d514541480d0a204461467036506752644f454d716c5570524b7a39315458796d5876486a444d75526d562b43303153716c7146564b346374466f5858346151574142416b41414569514141434142416b410d0a20414569514141434142416b41414569514141434142416b41414569514141434142416b41414569514141434142416b41414569514141434142416b41414569514141434142416b4141450d0a2069514141434142416b41414569514141434142416b41414569514141434142416b41414569514141434142416b41414569514141434142416b41414569514141434142416b41414569510d0a204141434142416b41414569514141434142416b41414569514141434142416b41414569514141434142416b41414569514141434142416b41414569514141434142416b414145695141410d0a20434142416b41414569514141434142416b41414569514141434142416b41414569514141434142416b41414569514141434142416b41414569514141434142416b4141456951414143410d0a2042416b41414569514141434142416b41414569514141434142416b41414569514141434142416b41414569514141434142416b41414569514141434142416b41414569514141434142410d0a206b41414569514141434142416b41414569514141434142416b41414569514141434142416b41414569514141434142416b41414569514141434142416b41414569514141434142416b410d0a20414569514141434142416b41414569514141434142416b41414569514141434142416b41414569514141434142416b41414569514141434142416b41414569514141434142416b4141450d0a2069514141434142416b41414569514141434142416b41414569514141434142416b41414569514141434142416b41414569514141434142416b41414569514141434142416b41414569510d0a204141434142416b41414569514141434142416b41414569514141434142416b41414569514141434142416b41414569514141434142416b41414569514141434142416b414145695141410d0a20434142416b41414569514141434142416b41414569514141434142416b41414569514141434142416b41414569514141434142416b41414569514141434142416b4141456951414143410d0a2042416b41414569514141434142416b41414569514141434142416b41414569514141434142416b41414569514141434142416b41414569514141434142416b41414569514141434142410d0a206b41414569514141434142416b41414569514141434142416b41414569514141434142416b41414569514141434142416b4141456951414143414250302f4d6e7434474843494e6e6b410d0a20414141415355564f524b35435949493d0d0a582d534f4349414c50524f46494c453b545950453d4e455854434c4f55443b582d4e432d53434f50453d76322d7075626c69736865643a687474703a2f2f6c6f63616c686f73743a3138300d0a2039322f752f6361726f6c0d0a434c4f55443a6361726f6c40687474703a2f2f6c6f63616c686f73743a31383039320d0a454e443a56434152440d0a', 'Database:carol.vcf', 1796914580, 'e68d2448da8e0322867c3fc139f759e1', 11223, 'carol');
INSERT INTO public.oc_cards VALUES (6, 3, '\x424547494e3a56434152440d0a56455253494f4e3a332e300d0a5549443a636172642d616c6963652d636f6e74616374732d3030310d0a464e3a436f6e74616374303031204578616d706c650d0a4e3a4578616d706c653b436f6e746163743030313b3b3b0d0a454d41494c3b545950453d574f524b3a63303031406578616d706c652e6f72670d0a54454c3b545950453d43454c4c3a2b343933303030303030310d0a454e443a56434152440d0a', 'card-001.vcf', 1796914589, '604054d8b9f6a8bfc5bcc39cef63ecf2', 175, 'card-alice-contacts-001');
INSERT INTO public.oc_cards VALUES (7, 3, '\x424547494e3a56434152440d0a56455253494f4e3a332e300d0a5549443a636172642d616c6963652d636f6e74616374732d3030320d0a464e3a436f6e74616374303032204578616d706c650d0a4e3a4578616d706c653b436f6e746163743030323b3b3b0d0a454d41494c3b545950453d574f524b3a63303032406578616d706c652e6f72670d0a54454c3b545950453d43454c4c3a2b343933303030303030320d0a454e443a56434152440d0a', 'card-002.vcf', 1796914589, '3eaa33b60061d13261573da5516b4545', 175, 'card-alice-contacts-002');
INSERT INTO public.oc_cards VALUES (8, 3, '\x424547494e3a56434152440d0a56455253494f4e3a332e300d0a5549443a636172642d616c6963652d636f6e74616374732d3030330d0a464e3a436f6e74616374303033204578616d706c650d0a4e3a4578616d706c653b436f6e746163743030333b3b3b0d0a454d41494c3b545950453d574f524b3a63303033406578616d706c652e6f72670d0a54454c3b545950453d43454c4c3a2b343933303030303030330d0a454e443a56434152440d0a', 'card-003.vcf', 1796914589, 'e8b56c00c963a6ea6f48ef1f9460f663', 175, 'card-alice-contacts-003');
INSERT INTO public.oc_cards VALUES (9, 3, '\x424547494e3a56434152440d0a56455253494f4e3a332e300d0a5549443a636172642d616c6963652d636f6e74616374732d3030340d0a464e3a436f6e74616374303034204578616d706c650d0a4e3a4578616d706c653b436f6e746163743030343b3b3b0d0a454d41494c3b545950453d574f524b3a63303034406578616d706c652e6f72670d0a54454c3b545950453d43454c4c3a2b343933303030303030340d0a424441593a313938352d30352d31340d0a4f52473a4578616d706c65203030343b53616c65730d0a4e4f54453a4d65742061742074686520666169725c2c20323032355c6e43616c6c206261636b0d0a454e443a56434152440d0a', 'card-004.vcf', 1796914589, '397615515f1a155778f355e2ce13bbce', 255, 'card-alice-contacts-004');
INSERT INTO public.oc_cards VALUES (10, 3, '\x424547494e3a56434152440d0a56455253494f4e3a332e300d0a5549443a636172642d616c6963652d636f6e74616374732d3030350d0a464e3a5a6fc3ab20c39c6e616c303035204578616d706c650d0a4e3a4578616d706c653b5a6fc3ab20c39c6e616c3030353b3b3b0d0a454d41494c3b545950453d574f524b3a63303035406578616d706c652e6f72670d0a54454c3b545950453d43454c4c3a2b343933303030303030350d0a454e443a56434152440d0a', 'card-005.vcf', 1796914589, 'b0c12e30e70d824156dfffc3d1dbdd40', 181, 'card-alice-contacts-005');
INSERT INTO public.oc_cards VALUES (11, 3, '\x424547494e3a56434152440d0a56455253494f4e3a332e300d0a5549443a636172642d616c6963652d636f6e74616374732d3030360d0a464e3a436f6e74616374303036204578616d706c650d0a4e3a4578616d706c653b436f6e746163743030363b3b3b0d0a454d41494c3b545950453d574f524b3a63303036406578616d706c652e6f72670d0a54454c3b545950453d43454c4c3a2b343933303030303030360d0a454e443a56434152440d0a', 'card-006.vcf', 1796914590, '30d56ac4e246484f247779c45422e7a5', 175, 'card-alice-contacts-006');
INSERT INTO public.oc_cards VALUES (12, 3, '\x424547494e3a56434152440d0a56455253494f4e3a332e300d0a5549443a636172642d616c6963652d636f6e74616374732d3030370d0a464e3a436f6e74616374303037204578616d706c650d0a4e3a4578616d706c653b436f6e746163743030373b3b3b0d0a454d41494c3b545950453d574f524b3a63303037406578616d706c652e6f72670d0a54454c3b545950453d43454c4c3a2b343933303030303030370d0a454e443a56434152440d0a', 'card-007.vcf', 1796914590, '3de1bc5ee9d5f9e5824ee1eabaf87a9e', 175, 'card-alice-contacts-007');
INSERT INTO public.oc_cards VALUES (13, 3, '\x424547494e3a56434152440d0a56455253494f4e3a332e300d0a5549443a636172642d616c6963652d636f6e74616374732d3030380d0a464e3a436f6e74616374303038204578616d706c650d0a4e3a4578616d706c653b436f6e746163743030383b3b3b0d0a454d41494c3b545950453d574f524b3a63303038406578616d706c652e6f72670d0a54454c3b545950453d43454c4c3a2b343933303030303030380d0a424441593a313938352d30392d31380d0a4f52473a4578616d706c65203030383b53616c65730d0a4e4f54453a4d65742061742074686520666169725c2c20323032355c6e43616c6c206261636b0d0a454e443a56434152440d0a', 'card-008.vcf', 1796914590, '98429aa8b20dcf69018518cdd95b606c', 255, 'card-alice-contacts-008');
INSERT INTO public.oc_cards VALUES (14, 3, '\x424547494e3a56434152440d0a56455253494f4e3a332e300d0a5549443a636172642d616c6963652d636f6e74616374732d3030390d0a464e3a436f6e74616374303039204578616d706c650d0a4e3a4578616d706c653b436f6e746163743030393b3b3b0d0a454d41494c3b545950453d574f524b3a63303039406578616d706c652e6f72670d0a54454c3b545950453d43454c4c3a2b343933303030303030390d0a454e443a56434152440d0a', 'card-009.vcf', 1796914590, 'fe819b570920544c002771fc3fe62095', 175, 'card-alice-contacts-009');
INSERT INTO public.oc_cards VALUES (15, 3, '\x424547494e3a56434152440d0a56455253494f4e3a332e300d0a5549443a636172642d616c6963652d636f6e74616374732d3031300d0a464e3a5a6fc3ab20c39c6e616c303130204578616d706c650d0a4e3a4578616d706c653b5a6fc3ab20c39c6e616c3031303b3b3b0d0a454d41494c3b545950453d574f524b3a63303130406578616d706c652e6f72670d0a54454c3b545950453d43454c4c3a2b343933303030303031300d0a454e443a56434152440d0a', 'card-010.vcf', 1796914590, '2d7bde9ecfb8aba8031cf0563721dc02', 181, 'card-alice-contacts-010');
INSERT INTO public.oc_cards VALUES (16, 3, '\x424547494e3a56434152440d0a56455253494f4e3a332e300d0a5549443a636172642d616c6963652d636f6e74616374732d3031310d0a464e3a436f6e74616374303131204578616d706c650d0a4e3a4578616d706c653b436f6e746163743031313b3b3b0d0a454d41494c3b545950453d574f524b3a63303131406578616d706c652e6f72670d0a54454c3b545950453d43454c4c3a2b343933303030303031310d0a454e443a56434152440d0a', 'card-011.vcf', 1796914590, 'fc1b67e6d7907f8290e09838b5989dd4', 175, 'card-alice-contacts-011');
INSERT INTO public.oc_cards VALUES (17, 3, '\x424547494e3a56434152440d0a56455253494f4e3a332e300d0a5549443a636172642d616c6963652d636f6e74616374732d3031320d0a464e3a436f6e74616374303132204578616d706c650d0a4e3a4578616d706c653b436f6e746163743031323b3b3b0d0a454d41494c3b545950453d574f524b3a63303132406578616d706c652e6f72670d0a54454c3b545950453d43454c4c3a2b343933303030303031320d0a424441593a313938352d30342d31330d0a4f52473a4578616d706c65203031323b53616c65730d0a4e4f54453a4d65742061742074686520666169725c2c20323032355c6e43616c6c206261636b0d0a454e443a56434152440d0a', 'card-012.vcf', 1796914590, 'f036c538d70d0aaca5a15a0ed74f993b', 255, 'card-alice-contacts-012');
INSERT INTO public.oc_cards VALUES (18, 6, '\x424547494e3a56434152440d0a56455253494f4e3a332e300d0a5549443a636172642d616c6963652d667269656e64732d3030310d0a464e3a436f6e74616374303031204578616d706c650d0a4e3a4578616d706c653b436f6e746163743030313b3b3b0d0a454d41494c3b545950453d574f524b3a63303031406578616d706c652e6f72670d0a54454c3b545950453d43454c4c3a2b343933303030303030310d0a454e443a56434152440d0a', 'card-001.vcf', 1796914591, '3bcd8d397b695d2369c52dd017d2bb4c', 174, 'card-alice-friends-001');
INSERT INTO public.oc_cards VALUES (19, 6, '\x424547494e3a56434152440d0a56455253494f4e3a332e300d0a5549443a636172642d616c6963652d667269656e64732d3030320d0a464e3a436f6e74616374303032204578616d706c650d0a4e3a4578616d706c653b436f6e746163743030323b3b3b0d0a454d41494c3b545950453d574f524b3a63303032406578616d706c652e6f72670d0a54454c3b545950453d43454c4c3a2b343933303030303030320d0a454e443a56434152440d0a', 'card-002.vcf', 1796914591, '707c0c81abbc5e2277974393c42db5db', 174, 'card-alice-friends-002');
INSERT INTO public.oc_cards VALUES (20, 6, '\x424547494e3a56434152440d0a56455253494f4e3a332e300d0a5549443a636172642d616c6963652d667269656e64732d3030330d0a464e3a436f6e74616374303033204578616d706c650d0a4e3a4578616d706c653b436f6e746163743030333b3b3b0d0a454d41494c3b545950453d574f524b3a63303033406578616d706c652e6f72670d0a54454c3b545950453d43454c4c3a2b343933303030303030330d0a454e443a56434152440d0a', 'card-003.vcf', 1796914591, 'ebb36d6378468035973a3d099e5734eb', 174, 'card-alice-friends-003');
INSERT INTO public.oc_cards VALUES (21, 6, '\x424547494e3a56434152440d0a56455253494f4e3a332e300d0a5549443a636172642d616c6963652d667269656e64732d3030340d0a464e3a436f6e74616374303034204578616d706c650d0a4e3a4578616d706c653b436f6e746163743030343b3b3b0d0a454d41494c3b545950453d574f524b3a63303034406578616d706c652e6f72670d0a54454c3b545950453d43454c4c3a2b343933303030303030340d0a424441593a313938352d30352d31340d0a4f52473a4578616d706c65203030343b53616c65730d0a4e4f54453a4d65742061742074686520666169725c2c20323032355c6e43616c6c206261636b0d0a454e443a56434152440d0a', 'card-004.vcf', 1796914591, 'bf201d5b7d1f31a816bedc4ae31bb0ff', 254, 'card-alice-friends-004');
INSERT INTO public.oc_cards VALUES (22, 6, '\x424547494e3a56434152440d0a56455253494f4e3a332e300d0a5549443a636172642d616c6963652d667269656e64732d3030350d0a464e3a5a6fc3ab20c39c6e616c303035204578616d706c650d0a4e3a4578616d706c653b5a6fc3ab20c39c6e616c3030353b3b3b0d0a454d41494c3b545950453d574f524b3a63303035406578616d706c652e6f72670d0a54454c3b545950453d43454c4c3a2b343933303030303030350d0a454e443a56434152440d0a', 'card-005.vcf', 1796914591, 'fe8bf7f4064bd941704082e39a19dbad', 180, 'card-alice-friends-005');


--
-- Data for Name: oc_cards_properties; Type: TABLE DATA; Schema: public; Owner: -
--

INSERT INTO public.oc_cards_properties VALUES (21, 1, 2, 'UID', 'alice', 0);
INSERT INTO public.oc_cards_properties VALUES (22, 1, 2, 'FN', 'Alice', 0);
INSERT INTO public.oc_cards_properties VALUES (23, 1, 2, 'N', 'Alice;;;;', 0);
INSERT INTO public.oc_cards_properties VALUES (24, 1, 2, 'EMAIL', 'alice@example.org', 0);
INSERT INTO public.oc_cards_properties VALUES (25, 1, 2, 'X-SOCIALPROFILE', 'http://localhost:18092/u/alice', 0);
INSERT INTO public.oc_cards_properties VALUES (26, 1, 2, 'CLOUD', 'alice@http://localhost:18092', 0);
INSERT INTO public.oc_cards_properties VALUES (37, 1, 3, 'UID', 'bob', 0);
INSERT INTO public.oc_cards_properties VALUES (38, 1, 3, 'FN', 'Bob', 0);
INSERT INTO public.oc_cards_properties VALUES (39, 1, 3, 'N', 'Bob;;;;', 0);
INSERT INTO public.oc_cards_properties VALUES (40, 1, 3, 'EMAIL', 'bob@example.org', 0);
INSERT INTO public.oc_cards_properties VALUES (41, 1, 3, 'X-SOCIALPROFILE', 'http://localhost:18092/u/bob', 0);
INSERT INTO public.oc_cards_properties VALUES (42, 1, 3, 'CLOUD', 'bob@http://localhost:18092', 0);
INSERT INTO public.oc_cards_properties VALUES (53, 1, 4, 'UID', 'carol', 0);
INSERT INTO public.oc_cards_properties VALUES (54, 1, 4, 'FN', 'Carol', 0);
INSERT INTO public.oc_cards_properties VALUES (55, 1, 4, 'N', 'Carol;;;;', 0);
INSERT INTO public.oc_cards_properties VALUES (56, 1, 4, 'EMAIL', 'carol@example.org', 0);
INSERT INTO public.oc_cards_properties VALUES (57, 1, 4, 'X-SOCIALPROFILE', 'http://localhost:18092/u/carol', 0);
INSERT INTO public.oc_cards_properties VALUES (58, 1, 4, 'CLOUD', 'carol@http://localhost:18092', 0);
INSERT INTO public.oc_cards_properties VALUES (75, 3, 6, 'UID', 'card-alice-contacts-001', 0);
INSERT INTO public.oc_cards_properties VALUES (76, 3, 6, 'FN', 'Contact001 Example', 0);
INSERT INTO public.oc_cards_properties VALUES (77, 3, 6, 'N', 'Example;Contact001;;;', 0);
INSERT INTO public.oc_cards_properties VALUES (78, 3, 6, 'EMAIL', 'c001@example.org', 0);
INSERT INTO public.oc_cards_properties VALUES (79, 3, 6, 'TEL', '+4930000001', 0);
INSERT INTO public.oc_cards_properties VALUES (80, 3, 7, 'UID', 'card-alice-contacts-002', 0);
INSERT INTO public.oc_cards_properties VALUES (81, 3, 7, 'FN', 'Contact002 Example', 0);
INSERT INTO public.oc_cards_properties VALUES (82, 3, 7, 'N', 'Example;Contact002;;;', 0);
INSERT INTO public.oc_cards_properties VALUES (83, 3, 7, 'EMAIL', 'c002@example.org', 0);
INSERT INTO public.oc_cards_properties VALUES (84, 3, 7, 'TEL', '+4930000002', 0);
INSERT INTO public.oc_cards_properties VALUES (85, 3, 8, 'UID', 'card-alice-contacts-003', 0);
INSERT INTO public.oc_cards_properties VALUES (86, 3, 8, 'FN', 'Contact003 Example', 0);
INSERT INTO public.oc_cards_properties VALUES (87, 3, 8, 'N', 'Example;Contact003;;;', 0);
INSERT INTO public.oc_cards_properties VALUES (88, 3, 8, 'EMAIL', 'c003@example.org', 0);
INSERT INTO public.oc_cards_properties VALUES (89, 3, 8, 'TEL', '+4930000003', 0);
INSERT INTO public.oc_cards_properties VALUES (90, 3, 9, 'UID', 'card-alice-contacts-004', 0);
INSERT INTO public.oc_cards_properties VALUES (91, 3, 9, 'FN', 'Contact004 Example', 0);
INSERT INTO public.oc_cards_properties VALUES (92, 3, 9, 'N', 'Example;Contact004;;;', 0);
INSERT INTO public.oc_cards_properties VALUES (93, 3, 9, 'EMAIL', 'c004@example.org', 0);
INSERT INTO public.oc_cards_properties VALUES (94, 3, 9, 'TEL', '+4930000004', 0);
INSERT INTO public.oc_cards_properties VALUES (95, 3, 9, 'BDAY', '1985-05-14', 0);
INSERT INTO public.oc_cards_properties VALUES (96, 3, 9, 'ORG', 'Example 004;Sales', 0);
INSERT INTO public.oc_cards_properties VALUES (97, 3, 9, 'NOTE', 'Met at the fair, 2025
Call back', 0);
INSERT INTO public.oc_cards_properties VALUES (98, 3, 10, 'UID', 'card-alice-contacts-005', 0);
INSERT INTO public.oc_cards_properties VALUES (99, 3, 10, 'FN', 'Zoë Ünal005 Example', 0);
INSERT INTO public.oc_cards_properties VALUES (100, 3, 10, 'N', 'Example;Zoë Ünal005;;;', 0);
INSERT INTO public.oc_cards_properties VALUES (101, 3, 10, 'EMAIL', 'c005@example.org', 0);
INSERT INTO public.oc_cards_properties VALUES (102, 3, 10, 'TEL', '+4930000005', 0);
INSERT INTO public.oc_cards_properties VALUES (103, 3, 11, 'UID', 'card-alice-contacts-006', 0);
INSERT INTO public.oc_cards_properties VALUES (104, 3, 11, 'FN', 'Contact006 Example', 0);
INSERT INTO public.oc_cards_properties VALUES (105, 3, 11, 'N', 'Example;Contact006;;;', 0);
INSERT INTO public.oc_cards_properties VALUES (106, 3, 11, 'EMAIL', 'c006@example.org', 0);
INSERT INTO public.oc_cards_properties VALUES (107, 3, 11, 'TEL', '+4930000006', 0);
INSERT INTO public.oc_cards_properties VALUES (108, 3, 12, 'UID', 'card-alice-contacts-007', 0);
INSERT INTO public.oc_cards_properties VALUES (109, 3, 12, 'FN', 'Contact007 Example', 0);
INSERT INTO public.oc_cards_properties VALUES (110, 3, 12, 'N', 'Example;Contact007;;;', 0);
INSERT INTO public.oc_cards_properties VALUES (111, 3, 12, 'EMAIL', 'c007@example.org', 0);
INSERT INTO public.oc_cards_properties VALUES (112, 3, 12, 'TEL', '+4930000007', 0);
INSERT INTO public.oc_cards_properties VALUES (113, 3, 13, 'UID', 'card-alice-contacts-008', 0);
INSERT INTO public.oc_cards_properties VALUES (114, 3, 13, 'FN', 'Contact008 Example', 0);
INSERT INTO public.oc_cards_properties VALUES (115, 3, 13, 'N', 'Example;Contact008;;;', 0);
INSERT INTO public.oc_cards_properties VALUES (116, 3, 13, 'EMAIL', 'c008@example.org', 0);
INSERT INTO public.oc_cards_properties VALUES (117, 3, 13, 'TEL', '+4930000008', 0);
INSERT INTO public.oc_cards_properties VALUES (118, 3, 13, 'BDAY', '1985-09-18', 0);
INSERT INTO public.oc_cards_properties VALUES (119, 3, 13, 'ORG', 'Example 008;Sales', 0);
INSERT INTO public.oc_cards_properties VALUES (120, 3, 13, 'NOTE', 'Met at the fair, 2025
Call back', 0);
INSERT INTO public.oc_cards_properties VALUES (121, 3, 14, 'UID', 'card-alice-contacts-009', 0);
INSERT INTO public.oc_cards_properties VALUES (122, 3, 14, 'FN', 'Contact009 Example', 0);
INSERT INTO public.oc_cards_properties VALUES (123, 3, 14, 'N', 'Example;Contact009;;;', 0);
INSERT INTO public.oc_cards_properties VALUES (124, 3, 14, 'EMAIL', 'c009@example.org', 0);
INSERT INTO public.oc_cards_properties VALUES (125, 3, 14, 'TEL', '+4930000009', 0);
INSERT INTO public.oc_cards_properties VALUES (126, 3, 15, 'UID', 'card-alice-contacts-010', 0);
INSERT INTO public.oc_cards_properties VALUES (127, 3, 15, 'FN', 'Zoë Ünal010 Example', 0);
INSERT INTO public.oc_cards_properties VALUES (128, 3, 15, 'N', 'Example;Zoë Ünal010;;;', 0);
INSERT INTO public.oc_cards_properties VALUES (129, 3, 15, 'EMAIL', 'c010@example.org', 0);
INSERT INTO public.oc_cards_properties VALUES (130, 3, 15, 'TEL', '+4930000010', 0);
INSERT INTO public.oc_cards_properties VALUES (131, 3, 16, 'UID', 'card-alice-contacts-011', 0);
INSERT INTO public.oc_cards_properties VALUES (132, 3, 16, 'FN', 'Contact011 Example', 0);
INSERT INTO public.oc_cards_properties VALUES (133, 3, 16, 'N', 'Example;Contact011;;;', 0);
INSERT INTO public.oc_cards_properties VALUES (134, 3, 16, 'EMAIL', 'c011@example.org', 0);
INSERT INTO public.oc_cards_properties VALUES (135, 3, 16, 'TEL', '+4930000011', 0);
INSERT INTO public.oc_cards_properties VALUES (136, 3, 17, 'UID', 'card-alice-contacts-012', 0);
INSERT INTO public.oc_cards_properties VALUES (137, 3, 17, 'FN', 'Contact012 Example', 0);
INSERT INTO public.oc_cards_properties VALUES (138, 3, 17, 'N', 'Example;Contact012;;;', 0);
INSERT INTO public.oc_cards_properties VALUES (139, 3, 17, 'EMAIL', 'c012@example.org', 0);
INSERT INTO public.oc_cards_properties VALUES (140, 3, 17, 'TEL', '+4930000012', 0);
INSERT INTO public.oc_cards_properties VALUES (141, 3, 17, 'BDAY', '1985-04-13', 0);
INSERT INTO public.oc_cards_properties VALUES (142, 3, 17, 'ORG', 'Example 012;Sales', 0);
INSERT INTO public.oc_cards_properties VALUES (143, 3, 17, 'NOTE', 'Met at the fair, 2025
Call back', 0);
INSERT INTO public.oc_cards_properties VALUES (144, 6, 18, 'UID', 'card-alice-friends-001', 0);
INSERT INTO public.oc_cards_properties VALUES (145, 6, 18, 'FN', 'Contact001 Example', 0);
INSERT INTO public.oc_cards_properties VALUES (146, 6, 18, 'N', 'Example;Contact001;;;', 0);
INSERT INTO public.oc_cards_properties VALUES (147, 6, 18, 'EMAIL', 'c001@example.org', 0);
INSERT INTO public.oc_cards_properties VALUES (148, 6, 18, 'TEL', '+4930000001', 0);
INSERT INTO public.oc_cards_properties VALUES (149, 6, 19, 'UID', 'card-alice-friends-002', 0);
INSERT INTO public.oc_cards_properties VALUES (150, 6, 19, 'FN', 'Contact002 Example', 0);
INSERT INTO public.oc_cards_properties VALUES (151, 6, 19, 'N', 'Example;Contact002;;;', 0);
INSERT INTO public.oc_cards_properties VALUES (152, 6, 19, 'EMAIL', 'c002@example.org', 0);
INSERT INTO public.oc_cards_properties VALUES (153, 6, 19, 'TEL', '+4930000002', 0);
INSERT INTO public.oc_cards_properties VALUES (154, 6, 20, 'UID', 'card-alice-friends-003', 0);
INSERT INTO public.oc_cards_properties VALUES (155, 6, 20, 'FN', 'Contact003 Example', 0);
INSERT INTO public.oc_cards_properties VALUES (156, 6, 20, 'N', 'Example;Contact003;;;', 0);
INSERT INTO public.oc_cards_properties VALUES (157, 6, 20, 'EMAIL', 'c003@example.org', 0);
INSERT INTO public.oc_cards_properties VALUES (158, 6, 20, 'TEL', '+4930000003', 0);
INSERT INTO public.oc_cards_properties VALUES (159, 6, 21, 'UID', 'card-alice-friends-004', 0);
INSERT INTO public.oc_cards_properties VALUES (160, 6, 21, 'FN', 'Contact004 Example', 0);
INSERT INTO public.oc_cards_properties VALUES (161, 6, 21, 'N', 'Example;Contact004;;;', 0);
INSERT INTO public.oc_cards_properties VALUES (162, 6, 21, 'EMAIL', 'c004@example.org', 0);
INSERT INTO public.oc_cards_properties VALUES (163, 6, 21, 'TEL', '+4930000004', 0);
INSERT INTO public.oc_cards_properties VALUES (164, 6, 21, 'BDAY', '1985-05-14', 0);
INSERT INTO public.oc_cards_properties VALUES (165, 6, 21, 'ORG', 'Example 004;Sales', 0);
INSERT INTO public.oc_cards_properties VALUES (166, 6, 21, 'NOTE', 'Met at the fair, 2025
Call back', 0);
INSERT INTO public.oc_cards_properties VALUES (167, 6, 22, 'UID', 'card-alice-friends-005', 0);
INSERT INTO public.oc_cards_properties VALUES (168, 6, 22, 'FN', 'Zoë Ünal005 Example', 0);
INSERT INTO public.oc_cards_properties VALUES (169, 6, 22, 'N', 'Example;Zoë Ünal005;;;', 0);
INSERT INTO public.oc_cards_properties VALUES (170, 6, 22, 'EMAIL', 'c005@example.org', 0);
INSERT INTO public.oc_cards_properties VALUES (171, 6, 22, 'TEL', '+4930000005', 0);
INSERT INTO public.oc_cards_properties VALUES (172, 4, 23, 'UID', 'card-bob-contacts-001', 0);
INSERT INTO public.oc_cards_properties VALUES (173, 4, 23, 'FN', 'Contact001 Example', 0);
INSERT INTO public.oc_cards_properties VALUES (174, 4, 23, 'N', 'Example;Contact001;;;', 0);
INSERT INTO public.oc_cards_properties VALUES (175, 4, 23, 'EMAIL', 'c001@example.org', 0);
INSERT INTO public.oc_cards_properties VALUES (176, 4, 23, 'TEL', '+4930000001', 0);
INSERT INTO public.oc_cards_properties VALUES (177, 4, 24, 'UID', 'card-bob-contacts-002', 0);
INSERT INTO public.oc_cards_properties VALUES (178, 4, 24, 'FN', 'Contact002 Example', 0);
INSERT INTO public.oc_cards_properties VALUES (179, 4, 24, 'N', 'Example;Contact002;;;', 0);
INSERT INTO public.oc_cards_properties VALUES (180, 4, 24, 'EMAIL', 'c002@example.org', 0);
INSERT INTO public.oc_cards_properties VALUES (181, 4, 24, 'TEL', '+4930000002', 0);
INSERT INTO public.oc_cards_properties VALUES (182, 4, 25, 'UID', 'card-bob-contacts-003', 0);
INSERT INTO public.oc_cards_properties VALUES (183, 4, 25, 'FN', 'Contact003 Example', 0);
INSERT INTO public.oc_cards_properties VALUES (184, 4, 25, 'N', 'Example;Contact003;;;', 0);
INSERT INTO public.oc_cards_properties VALUES (185, 4, 25, 'EMAIL', 'c003@example.org', 0);
INSERT INTO public.oc_cards_properties VALUES (186, 4, 25, 'TEL', '+4930000003', 0);


--
-- Data for Name: oc_dav_absence; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: oc_dav_cal_proxy; Type: TABLE DATA; Schema: public; Owner: -
--

INSERT INTO public.oc_dav_cal_proxy VALUES (1, 'principals/users/alice', 'principals/users/bob', 3);


--
-- Data for Name: oc_dav_shares; Type: TABLE DATA; Schema: public; Owner: -
--

INSERT INTO public.oc_dav_shares VALUES (1, 'principals/users/bob', 'calendar', 2, 6, NULL, NULL);
INSERT INTO public.oc_dav_shares VALUES (2, 'principals/groups/team', 'calendar', 3, 6, NULL, NULL);
INSERT INTO public.oc_dav_shares VALUES (3, 'principals/users/alice', 'calendar', 2, 9, NULL, NULL);
INSERT INTO public.oc_dav_shares VALUES (4, 'principals/users/carol', 'calendar', 5, 6, NULL, NULL);
INSERT INTO public.oc_dav_shares VALUES (5, 'principals/users/alice', 'calendar', 4, 7, 'f3tQrtqXAXPEPALS', NULL);
INSERT INTO public.oc_dav_shares VALUES (6, 'principals/users/bob', 'addressbook', 2, 6, NULL, NULL);


--
-- Data for Name: oc_group_user; Type: TABLE DATA; Schema: public; Owner: -
--

INSERT INTO public.oc_group_user VALUES ('admin', 'admin');
INSERT INTO public.oc_group_user VALUES ('team', 'carol');
INSERT INTO public.oc_group_user VALUES ('team', 'dave');
INSERT INTO public.oc_group_user VALUES ('staff', 'alice');
INSERT INTO public.oc_group_user VALUES ('staff', 'bob');


--
-- Data for Name: oc_groups; Type: TABLE DATA; Schema: public; Owner: -
--

INSERT INTO public.oc_groups VALUES ('admin', 'admin');
INSERT INTO public.oc_groups VALUES ('team', 'team');
INSERT INTO public.oc_groups VALUES ('staff', 'staff');


--
-- Data for Name: oc_preferences; Type: TABLE DATA; Schema: public; Owner: -
--

INSERT INTO public.oc_preferences VALUES ('admin', 'login', 'lastLogin', '1796914537', 0, 2, 0, '');
INSERT INTO public.oc_preferences VALUES ('admin', 'login', 'firstLogin', '1796914537', 0, 2, 0, '');
INSERT INTO public.oc_preferences VALUES ('admin', 'activity', 'configured', 'yes', 0, 0, 0, '');
INSERT INTO public.oc_preferences VALUES ('admin', 'firstrunwizard', 'apphint', '19', 0, 2, 0, '');
INSERT INTO public.oc_preferences VALUES ('admin', 'password_policy', 'failedLoginAttempts', '0', 0, 0, 0, '');
INSERT INTO public.oc_preferences VALUES ('admin', 'circles', 'userSingleId', 'ZXgeOMNvcIO2Ya9xQeqItMVF6ZmGD1t', 0, 1, 2, 'ZXgeOMNvcIO2Ya9xQeqItMVF6ZmGD1t');
INSERT INTO public.oc_preferences VALUES ('admin', 'files_sharing', 'user_needs_share_refresh', '0', 0, 4, 0, '');
INSERT INTO public.oc_preferences VALUES ('admin', 'core', 'templateDirectory', 'Templates/', 0, 0, 0, '');
INSERT INTO public.oc_preferences VALUES ('alice', 'circles', 'userSingleId', '9aJ73ZBbgXrS8HQ1DxWKlYJOVGKrZJQ', 0, 1, 2, '9aJ73ZBbgXrS8HQ1DxWKlYJOVGKrZJQ');
INSERT INTO public.oc_preferences VALUES ('alice', 'avatar', 'generated', 'true', 0, 0, 0, '');
INSERT INTO public.oc_preferences VALUES ('alice', 'avatar', 'version', '1', 0, 0, 0, '');
INSERT INTO public.oc_preferences VALUES ('alice', 'settings', 'email', 'alice@example.org', 0, 1, 2, 'alice@example.org');
INSERT INTO public.oc_preferences VALUES ('bob', 'circles', 'userSingleId', 'ZztBKpjJPxNxeWZx9YUV1FuBkFo9qUN', 0, 1, 2, 'ZztBKpjJPxNxeWZx9YUV1FuBkFo9qUN');
INSERT INTO public.oc_preferences VALUES ('bob', 'avatar', 'generated', 'true', 0, 0, 0, '');
INSERT INTO public.oc_preferences VALUES ('bob', 'avatar', 'version', '1', 0, 0, 0, '');
INSERT INTO public.oc_preferences VALUES ('bob', 'settings', 'email', 'bob@example.org', 0, 1, 2, 'bob@example.org');
INSERT INTO public.oc_preferences VALUES ('carol', 'circles', 'userSingleId', 'oJOzWRnR4fpBYJMZ1leYAO1ycLN3jaL', 0, 1, 2, 'oJOzWRnR4fpBYJMZ1leYAO1ycLN3jaL');
INSERT INTO public.oc_preferences VALUES ('carol', 'avatar', 'generated', 'true', 0, 0, 0, '');
INSERT INTO public.oc_preferences VALUES ('carol', 'avatar', 'version', '1', 0, 0, 0, '');
INSERT INTO public.oc_preferences VALUES ('carol', 'settings', 'email', 'carol@example.org', 0, 1, 2, 'carol@example.org');
INSERT INTO public.oc_preferences VALUES ('dave', 'circles', 'userSingleId', 'vY9s2AE5D9gN4OgRexFiSB32YhEvEHs', 0, 1, 2, 'vY9s2AE5D9gN4OgRexFiSB32YhEvEHs');
INSERT INTO public.oc_preferences VALUES ('dave', 'avatar', 'generated', 'true', 0, 0, 0, '');
INSERT INTO public.oc_preferences VALUES ('dave', 'avatar', 'version', '1', 0, 0, 0, '');
INSERT INTO public.oc_preferences VALUES ('dave', 'settings', 'email', 'dave@example.org', 0, 1, 2, 'dave@example.org');
INSERT INTO public.oc_preferences VALUES ('dave', 'core', 'enabled', 'false', 0, 0, 0, '');
INSERT INTO public.oc_preferences VALUES ('alice', 'login', 'lastLogin', '1796914582', 0, 2, 0, '');
INSERT INTO public.oc_preferences VALUES ('alice', 'login', 'firstLogin', '1796914582', 0, 2, 0, '');
INSERT INTO public.oc_preferences VALUES ('alice', 'activity', 'configured', 'yes', 0, 0, 0, '');
INSERT INTO public.oc_preferences VALUES ('alice', 'password_policy', 'failedLoginAttempts', '0', 0, 0, 0, '');
INSERT INTO public.oc_preferences VALUES ('alice', 'files_sharing', 'user_needs_share_refresh', '0', 0, 4, 0, '');
INSERT INTO public.oc_preferences VALUES ('alice', 'core', 'templateDirectory', 'Templates/', 0, 0, 0, '');
INSERT INTO public.oc_preferences VALUES ('bob', 'login', 'lastLogin', '1796914584', 0, 2, 0, '');
INSERT INTO public.oc_preferences VALUES ('bob', 'login', 'firstLogin', '1796914584', 0, 2, 0, '');
INSERT INTO public.oc_preferences VALUES ('bob', 'activity', 'configured', 'yes', 0, 0, 0, '');
INSERT INTO public.oc_preferences VALUES ('bob', 'password_policy', 'failedLoginAttempts', '0', 0, 0, 0, '');
INSERT INTO public.oc_preferences VALUES ('bob', 'files_sharing', 'user_needs_share_refresh', '0', 0, 4, 0, '');
INSERT INTO public.oc_preferences VALUES ('bob', 'core', 'templateDirectory', 'Templates/', 0, 0, 0, '');
INSERT INTO public.oc_preferences VALUES ('carol', 'login', 'lastLogin', '1796914587', 0, 2, 0, '');
INSERT INTO public.oc_preferences VALUES ('carol', 'login', 'firstLogin', '1796914587', 0, 2, 0, '');
INSERT INTO public.oc_preferences VALUES ('carol', 'activity', 'configured', 'yes', 0, 0, 0, '');
INSERT INTO public.oc_preferences VALUES ('carol', 'password_policy', 'failedLoginAttempts', '0', 0, 0, 0, '');
INSERT INTO public.oc_preferences VALUES ('carol', 'files_sharing', 'user_needs_share_refresh', '0', 0, 4, 0, '');
INSERT INTO public.oc_preferences VALUES ('carol', 'core', 'templateDirectory', 'Templates/', 0, 0, 0, '');


--
-- Data for Name: oc_properties; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: oc_schedulingobjects; Type: TABLE DATA; Schema: public; Owner: -
--



--
-- Data for Name: oc_users; Type: TABLE DATA; Schema: public; Owner: -
--

INSERT INTO public.oc_users VALUES ('admin', NULL, '3|$argon2id$v=19$m=65536,t=4,p=1$M2VTUU5TMlpTLklEdW01eA$6etSL+Pf8niWaSbJ2TA5QfkcGGgkZWwAAw89ffnMBKw', 'admin');
INSERT INTO public.oc_users VALUES ('alice', 'Alice', '3|$argon2id$v=19$m=65536,t=4,p=1$emFleFgzQy4zOUJ2b2ZMOA$jU8fC1jdN/f7H9MRgjJ4N3azCOUEKWUbAgYbLxXibak', 'alice');
INSERT INTO public.oc_users VALUES ('bob', 'Bob', '3|$argon2id$v=19$m=65536,t=4,p=1$c0o5MjcuRVV3bW9QN0pReQ$6KmTxaaF6or/lQaqLJvXdXRQ1IQOgUdGGcSp76sRO08', 'bob');
INSERT INTO public.oc_users VALUES ('carol', 'Carol', '3|$argon2id$v=19$m=65536,t=4,p=1$dk5RS04xRHQ5cEtHdXFFMQ$Fbf/aBJ8e3QIhrB0MAU6Dlh7Q15tARYoIKBla96AqL4', 'carol');
INSERT INTO public.oc_users VALUES ('dave', 'Dave', '3|$argon2id$v=19$m=65536,t=4,p=1$b3J4Lng0VVU0OGp2Vk9HQg$QyQscMT05/8wif6vSONlnAoBzuJFbkjJnKE1uc68waM', 'dave');


--
-- Name: oc_addressbookchanges_id_seq; Type: SEQUENCE SET; Schema: public; Owner: -
--

SELECT pg_catalog.setval('public.oc_addressbookchanges_id_seq', 35, true);


--
-- Name: oc_addressbooks_id_seq; Type: SEQUENCE SET; Schema: public; Owner: -
--

SELECT pg_catalog.setval('public.oc_addressbooks_id_seq', 6, true);


--
-- Name: oc_authtoken_id_seq; Type: SEQUENCE SET; Schema: public; Owner: -
--

SELECT pg_catalog.setval('public.oc_authtoken_id_seq', 3, true);


--
-- Name: oc_calendarchanges_id_seq; Type: SEQUENCE SET; Schema: public; Owner: -
--

SELECT pg_catalog.setval('public.oc_calendarchanges_id_seq', 25, true);


--
-- Name: oc_calendarobjects_id_seq; Type: SEQUENCE SET; Schema: public; Owner: -
--

SELECT pg_catalog.setval('public.oc_calendarobjects_id_seq', 23, true);


--
-- Name: oc_calendars_federated_id_seq; Type: SEQUENCE SET; Schema: public; Owner: -
--

SELECT pg_catalog.setval('public.oc_calendars_federated_id_seq', 1, false);


--
-- Name: oc_calendars_id_seq; Type: SEQUENCE SET; Schema: public; Owner: -
--

SELECT pg_catalog.setval('public.oc_calendars_id_seq', 13, true);


--
-- Name: oc_calendarsubscriptions_id_seq; Type: SEQUENCE SET; Schema: public; Owner: -
--

SELECT pg_catalog.setval('public.oc_calendarsubscriptions_id_seq', 1, true);


--
-- Name: oc_cards_id_seq; Type: SEQUENCE SET; Schema: public; Owner: -
--

SELECT pg_catalog.setval('public.oc_cards_id_seq', 25, true);


--
-- Name: oc_cards_properties_id_seq; Type: SEQUENCE SET; Schema: public; Owner: -
--

SELECT pg_catalog.setval('public.oc_cards_properties_id_seq', 186, true);


--
-- Name: oc_dav_absence_id_seq; Type: SEQUENCE SET; Schema: public; Owner: -
--

SELECT pg_catalog.setval('public.oc_dav_absence_id_seq', 1, false);


--
-- Name: oc_dav_cal_proxy_id_seq; Type: SEQUENCE SET; Schema: public; Owner: -
--

SELECT pg_catalog.setval('public.oc_dav_cal_proxy_id_seq', 1, true);


--
-- Name: oc_dav_shares_id_seq; Type: SEQUENCE SET; Schema: public; Owner: -
--

SELECT pg_catalog.setval('public.oc_dav_shares_id_seq', 6, true);


--
-- Name: oc_properties_id_seq; Type: SEQUENCE SET; Schema: public; Owner: -
--

SELECT pg_catalog.setval('public.oc_properties_id_seq', 1, false);


--
-- Name: oc_schedulingobjects_id_seq; Type: SEQUENCE SET; Schema: public; Owner: -
--

SELECT pg_catalog.setval('public.oc_schedulingobjects_id_seq', 1, false);


--
-- Name: oc_accounts oc_accounts_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.oc_accounts
    ADD CONSTRAINT oc_accounts_pkey PRIMARY KEY (uid);


--
-- Name: oc_addressbookchanges oc_addressbookchanges_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.oc_addressbookchanges
    ADD CONSTRAINT oc_addressbookchanges_pkey PRIMARY KEY (id);


--
-- Name: oc_addressbooks oc_addressbooks_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.oc_addressbooks
    ADD CONSTRAINT oc_addressbooks_pkey PRIMARY KEY (id);


--
-- Name: oc_authtoken oc_authtoken_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.oc_authtoken
    ADD CONSTRAINT oc_authtoken_pkey PRIMARY KEY (id);


--
-- Name: oc_calendarchanges oc_calendarchanges_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.oc_calendarchanges
    ADD CONSTRAINT oc_calendarchanges_pkey PRIMARY KEY (id);


--
-- Name: oc_calendarobjects oc_calendarobjects_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.oc_calendarobjects
    ADD CONSTRAINT oc_calendarobjects_pkey PRIMARY KEY (id);


--
-- Name: oc_calendars_federated oc_calendars_federated_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.oc_calendars_federated
    ADD CONSTRAINT oc_calendars_federated_pkey PRIMARY KEY (id);


--
-- Name: oc_calendars oc_calendars_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.oc_calendars
    ADD CONSTRAINT oc_calendars_pkey PRIMARY KEY (id);


--
-- Name: oc_calendarsubscriptions oc_calendarsubscriptions_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.oc_calendarsubscriptions
    ADD CONSTRAINT oc_calendarsubscriptions_pkey PRIMARY KEY (id);


--
-- Name: oc_cards oc_cards_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.oc_cards
    ADD CONSTRAINT oc_cards_pkey PRIMARY KEY (id);


--
-- Name: oc_cards_properties oc_cards_properties_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.oc_cards_properties
    ADD CONSTRAINT oc_cards_properties_pkey PRIMARY KEY (id);


--
-- Name: oc_dav_absence oc_dav_absence_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.oc_dav_absence
    ADD CONSTRAINT oc_dav_absence_pkey PRIMARY KEY (id);


--
-- Name: oc_dav_cal_proxy oc_dav_cal_proxy_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.oc_dav_cal_proxy
    ADD CONSTRAINT oc_dav_cal_proxy_pkey PRIMARY KEY (id);


--
-- Name: oc_dav_shares oc_dav_shares_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.oc_dav_shares
    ADD CONSTRAINT oc_dav_shares_pkey PRIMARY KEY (id);


--
-- Name: oc_group_user oc_group_user_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.oc_group_user
    ADD CONSTRAINT oc_group_user_pkey PRIMARY KEY (gid, uid);


--
-- Name: oc_groups oc_groups_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.oc_groups
    ADD CONSTRAINT oc_groups_pkey PRIMARY KEY (gid);


--
-- Name: oc_preferences oc_preferences_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.oc_preferences
    ADD CONSTRAINT oc_preferences_pkey PRIMARY KEY (userid, appid, configkey);


--
-- Name: oc_properties oc_properties_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.oc_properties
    ADD CONSTRAINT oc_properties_pkey PRIMARY KEY (id);


--
-- Name: oc_schedulingobjects oc_schedulingobjects_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.oc_schedulingobjects
    ADD CONSTRAINT oc_schedulingobjects_pkey PRIMARY KEY (id);


--
-- Name: oc_users oc_users_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.oc_users
    ADD CONSTRAINT oc_users_pkey PRIMARY KEY (uid);


--
-- Name: addressbook_index; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX addressbook_index ON public.oc_addressbooks USING btree (principaluri, uri);


--
-- Name: addressbookid_synctoken; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX addressbookid_synctoken ON public.oc_addressbookchanges USING btree (addressbookid, synctoken);


--
-- Name: authtoken_last_activity_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX authtoken_last_activity_idx ON public.oc_authtoken USING btree (last_activity);


--
-- Name: authtoken_token_index; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX authtoken_token_index ON public.oc_authtoken USING btree (token);


--
-- Name: authtoken_uid_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX authtoken_uid_index ON public.oc_authtoken USING btree (uid);


--
-- Name: calendars_index; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX calendars_index ON public.oc_calendars USING btree (principaluri, uri);


--
-- Name: calid_type_synctoken; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX calid_type_synctoken ON public.oc_calendarchanges USING btree (calendarid, calendartype, synctoken);


--
-- Name: calobj_clssfction_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX calobj_clssfction_index ON public.oc_calendarobjects USING btree (classification);


--
-- Name: calobjects_by_uid_index; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX calobjects_by_uid_index ON public.oc_calendarobjects USING btree (calendarid, calendartype, uid);


--
-- Name: calobjects_index; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX calobjects_index ON public.oc_calendarobjects USING btree (calendarid, calendartype, uri);


--
-- Name: cals_princ_del_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX cals_princ_del_idx ON public.oc_calendars USING btree (principaluri, deleted_at);


--
-- Name: calsub_index; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX calsub_index ON public.oc_calendarsubscriptions USING btree (principaluri, uri);


--
-- Name: card_contactid_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX card_contactid_index ON public.oc_cards_properties USING btree (cardid);


--
-- Name: card_name_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX card_name_index ON public.oc_cards_properties USING btree (name);


--
-- Name: card_value_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX card_value_index ON public.oc_cards_properties USING btree (value);


--
-- Name: cards_abiduri; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX cards_abiduri ON public.oc_cards USING btree (addressbookid, uri);


--
-- Name: cards_prop_abid_name_value; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX cards_prop_abid_name_value ON public.oc_cards_properties USING btree (addressbookid, name, value);


--
-- Name: dav_absence_uid_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX dav_absence_uid_idx ON public.oc_dav_absence USING btree (user_id);


--
-- Name: dav_cal_proxy_ipid; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX dav_cal_proxy_ipid ON public.oc_dav_cal_proxy USING btree (proxy_id);


--
-- Name: dav_cal_proxy_uidx; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX dav_cal_proxy_uidx ON public.oc_dav_cal_proxy USING btree (owner_id, proxy_id, permissions);


--
-- Name: dav_shares_index; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX dav_shares_index ON public.oc_dav_shares USING btree (principaluri, resourceid, type, publicuri);


--
-- Name: dav_shares_resourceid_access; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX dav_shares_resourceid_access ON public.oc_dav_shares USING btree (resourceid, access);


--
-- Name: dav_shares_resourceid_type; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX dav_shares_resourceid_type ON public.oc_dav_shares USING btree (resourceid, type);


--
-- Name: fedcals_last_sync_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX fedcals_last_sync_index ON public.oc_calendars_federated USING btree (last_sync);


--
-- Name: fedcals_uris_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX fedcals_uris_index ON public.oc_calendars_federated USING btree (principaluri, uri);


--
-- Name: gu_uid_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX gu_uid_index ON public.oc_group_user USING btree (uid);


--
-- Name: prefs_app_key_ind_fl_i; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX prefs_app_key_ind_fl_i ON public.oc_preferences USING btree (appid, configkey, indexed, flags);


--
-- Name: prefs_uid_lazy_i; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX prefs_uid_lazy_i ON public.oc_preferences USING btree (userid, lazy);


--
-- Name: properties_name_path_user; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX properties_name_path_user ON public.oc_properties USING btree (propertyname, propertypath, userid);


--
-- Name: properties_path_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX properties_path_index ON public.oc_properties USING btree (userid, propertypath);


--
-- Name: properties_pathonly_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX properties_pathonly_index ON public.oc_properties USING btree (propertypath);


--
-- Name: schedulobj_lastmodified_idx; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX schedulobj_lastmodified_idx ON public.oc_schedulingobjects USING btree (lastmodified);


--
-- Name: schedulobj_principuri_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX schedulobj_principuri_index ON public.oc_schedulingobjects USING btree (principaluri);


--
-- Name: user_uid_lower; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX user_uid_lower ON public.oc_users USING btree (uid_lower);


--
-- PostgreSQL database dump complete
--


