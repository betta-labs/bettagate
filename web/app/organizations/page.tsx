"use client";

import React, { useCallback, useEffect, useState } from "react";
import { Building2, Plus, Trash2, Users, Pencil } from "lucide-react";
import { api, getErrorMessage, Organization, OrgMember } from "../../lib/api";
import { Button, EmptyState, LoadingSpinner, Modal, PageHeader, useToast } from "../../components/ui";
import { DataTable, Mono, Panel, StatusPill } from "../../components/gateway";
import { useI18n } from "../../lib/i18n";

export default function OrganizationsPage() {
    const { t } = useI18n();
    const toast = useToast();
    const [orgs, setOrgs] = useState<Organization[]>([]);
    const [name, setName] = useState("");
    const [slug, setSlug] = useState("");
    const [loading, setLoading] = useState(true);

    // Edit Org modal
    const [editingOrg, setEditingOrg] = useState<Organization | null>(null);
    const [editName, setEditName] = useState("");
    const [editStatus, setEditStatus] = useState("active");

    // Members modal
    const [memberOrg, setMemberOrg] = useState<Organization | null>(null);
    const [members, setMembers] = useState<OrgMember[]>([]);
    const [membersLoading, setMembersLoading] = useState(false);
    const [inviteEmail, setInviteEmail] = useState("");
    const [inviteRole, setInviteRole] = useState("member");

    const load = useCallback(async () => {
        setLoading(true);
        try {
            setOrgs(await api.getOrganizations());
        } catch (err: unknown) {
            toast.error(getErrorMessage(err));
        } finally {
            setLoading(false);
        }
    }, [toast]);

    useEffect(() => {
        void load();
    }, [load]);

    const handleCreate = async (e: React.FormEvent) => {
        e.preventDefault();
        if (!name.trim() || !slug.trim()) return;
        try {
            await api.createOrganization({ name: name.trim(), slug: slug.trim() });
            toast.success(t("organizations.created"));
            setName("");
            setSlug("");
            void load();
        } catch (err: unknown) {
            toast.error(getErrorMessage(err));
        }
    };

    const handleUpdateOrg = async (e: React.FormEvent) => {
        e.preventDefault();
        if (!editingOrg || !editName.trim()) return;
        try {
            await api.updateOrganization(editingOrg.id, { name: editName.trim(), status: editStatus });
            toast.success(t("common.saved"));
            setEditingOrg(null);
            void load();
        } catch (err: unknown) {
            toast.error(getErrorMessage(err));
        }
    };

    const handleDelete = async (id: string, orgName: string) => {
        if (!window.confirm(t("organizations.deleteConfirm").replace("{name}", orgName))) return;
        try {
            await api.deleteOrganization(id);
            toast.success(t("common.deleted"));
            void load();
        } catch (err: unknown) {
            toast.error(getErrorMessage(err, t("common.deleteFailed")));
        }
    };

    const openMembers = async (org: Organization) => {
        setMemberOrg(org);
        setMembersLoading(true);
        try {
            setMembers(await api.getOrgMembers(org.id));
        } catch (err: unknown) {
            toast.error(getErrorMessage(err));
            setMembers([]);
        } finally {
            setMembersLoading(false);
        }
    };

    const handleAddMember = async (e: React.FormEvent) => {
        e.preventDefault();
        if (!memberOrg || !inviteEmail.trim()) return;
        try {
            await api.addOrgMember(memberOrg.id, { email: inviteEmail.trim(), role: inviteRole });
            toast.success(t("common.saved"));
            setInviteEmail("");
            setMembers(await api.getOrgMembers(memberOrg.id));
        } catch (err: unknown) {
            toast.error(getErrorMessage(err));
        }
    };

    const handleRoleChange = async (userID: string, role: string) => {
        if (!memberOrg) return;
        try {
            await api.updateOrgMemberRole(memberOrg.id, userID, role);
            toast.success(t("common.saved"));
            setMembers(await api.getOrgMembers(memberOrg.id));
        } catch (err: unknown) {
            toast.error(getErrorMessage(err));
        }
    };

    const handleRemoveMember = async (userID: string) => {
        if (!memberOrg) return;
        try {
            await api.removeOrgMember(memberOrg.id, userID);
            toast.success(t("common.deleted"));
            setMembers(await api.getOrgMembers(memberOrg.id));
        } catch (err: unknown) {
            toast.error(getErrorMessage(err));
        }
    };

    return (
        <div>
            <PageHeader title={t("organizations.title")} subtitle={t("organizations.subtitle")} />

            <div style={{ display: "grid", gridTemplateColumns: "1fr 2fr", gap: "1.5rem", alignItems: "start" }}>
                <Panel title={t("organizations.create")}>
                    <form onSubmit={handleCreate} style={{ display: "flex", flexDirection: "column", gap: "0.9rem" }}>
                        <input
                            className="input"
                            placeholder={t("organizations.namePlaceholder")}
                            value={name}
                            onChange={(e) => setName(e.target.value)}
                            required
                        />
                        <input
                            className="input"
                            placeholder={t("organizations.slugPlaceholder")}
                            value={slug}
                            onChange={(e) => setSlug(e.target.value)}
                            required
                        />
                        <Button type="submit" variant="primary" icon={<Plus style={{ width: "14px", height: "14px" }} />}>
                            {t("common.create")}
                        </Button>
                    </form>
                </Panel>

                <Panel title={`${t("organizations.title")} (${orgs.length})`} style={{ padding: 0, overflow: "hidden" }}>
                    {loading ? (
                        <div style={{ padding: "2rem" }}>
                            <LoadingSpinner />
                        </div>
                    ) : orgs.length === 0 ? (
                        <EmptyState
                            icon={<Building2 style={{ width: "28px", height: "28px" }} />}
                            title={t("organizations.title")}
                            description={t("organizations.empty")}
                        />
                    ) : (
                        <DataTable
                            columns={[
                                {
                                    key: "name",
                                    header: t("common.name"),
                                    render: (o: Organization) => (
                                        <div>
                                            <div style={{ fontWeight: 600 }}>{o.name}</div>
                                            <span style={{ fontSize: "0.74rem", color: "var(--muted-foreground)" }}>
                                                <Mono>{o.slug}</Mono>
                                            </span>
                                        </div>
                                    ),
                                },
                                {
                                    key: "status",
                                    header: t("common.status"),
                                    render: (o: Organization) => (
                                        <StatusPill tone={o.status === "active" ? "success" : "neutral"} dot>
                                            {o.status}
                                        </StatusPill>
                                    ),
                                },
                                {
                                    key: "actions",
                                    header: t("common.actions"),
                                    align: "right",
                                    render: (o: Organization) => (
                                        <div style={{ display: "inline-flex", gap: "0.4rem" }}>
                                            <Button
                                                variant="secondary"
                                                icon={<Users style={{ width: "13px", height: "13px" }} />}
                                                onClick={() => void openMembers(o)}
                                            >
                                                {t("organizations.members")}
                                            </Button>
                                            <Button
                                                variant="ghost"
                                                icon={<Pencil style={{ width: "13px", height: "13px" }} />}
                                                onClick={() => {
                                                    setEditingOrg(o);
                                                    setEditName(o.name);
                                                    setEditStatus(o.status);
                                                }}
                                            >
                                                {t("providers.edit")}
                                            </Button>
                                            <Button
                                                variant="danger"
                                                icon={<Trash2 style={{ width: "13px", height: "13px" }} />}
                                                onClick={() => void handleDelete(o.id, o.name)}
                                            >
                                                {t("common.delete")}
                                            </Button>
                                        </div>
                                    ),
                                },
                            ]}
                            data={orgs}
                            rowKey={(o) => o.id}
                        />
                    )}
                </Panel>
            </div>

            {/* Edit Organization Modal */}
            <Modal
                isOpen={!!editingOrg}
                onClose={() => setEditingOrg(null)}
                title={t("organizations.editTitle")}
                maxWidth="420px"
            >
                <form onSubmit={handleUpdateOrg} style={{ display: "flex", flexDirection: "column", gap: "1rem" }}>
                    <div className="form-group" style={{ marginBottom: 0 }}>
                        <label className="form-label">{t("common.name")}</label>
                        <input className="input" value={editName} onChange={(e) => setEditName(e.target.value)} required />
                    </div>
                    <div className="form-group" style={{ marginBottom: 0 }}>
                        <label className="form-label">{t("common.status")}</label>
                        <select className="form-select" value={editStatus} onChange={(e) => setEditStatus(e.target.value)}>
                            <option value="active">active</option>
                            <option value="disabled">disabled</option>
                        </select>
                    </div>
                    <div style={{ display: "flex", justifyContent: "flex-end", gap: "0.5rem" }}>
                        <Button type="button" variant="ghost" onClick={() => setEditingOrg(null)}>
                            {t("common.cancel")}
                        </Button>
                        <Button type="submit" variant="primary">
                            {t("common.save")}
                        </Button>
                    </div>
                </form>
            </Modal>

            {/* Organization Members Modal */}
            <Modal
                isOpen={!!memberOrg}
                onClose={() => setMemberOrg(null)}
                title={`${t("organizations.membersTitle")} — ${memberOrg?.name || ""}`}
                maxWidth="640px"
            >
                <div style={{ display: "flex", flexDirection: "column", gap: "1rem" }}>
                    <form onSubmit={handleAddMember} style={{ display: "grid", gridTemplateColumns: "2fr 1fr auto", gap: "0.6rem" }}>
                        <input
                            type="email"
                            className="input"
                            placeholder={t("organizations.inviteEmail")}
                            value={inviteEmail}
                            onChange={(e) => setInviteEmail(e.target.value)}
                            required
                        />
                        <select className="form-select" value={inviteRole} onChange={(e) => setInviteRole(e.target.value)}>
                            <option value="member">{t("organizations.roleMember")}</option>
                            <option value="org_admin">{t("organizations.roleAdmin")}</option>
                        </select>
                        <Button type="submit" variant="primary" icon={<Plus style={{ width: "14px", height: "14px" }} />}>
                            {t("organizations.addMember")}
                        </Button>
                    </form>

                    {membersLoading ? (
                        <LoadingSpinner />
                    ) : members.length === 0 ? (
                        <p style={{ color: "var(--muted-foreground)", fontSize: "0.85rem", textAlign: "center", padding: "1.5rem 0" }}>
                            {t("organizations.noMembers")}
                        </p>
                    ) : (
                        <DataTable
                            columns={[
                                {
                                    key: "email",
                                    header: t("organizations.inviteEmail"),
                                    render: (m: OrgMember) => (
                                        <div>
                                            <div style={{ fontWeight: 500 }}>{m.email}</div>
                                            <span style={{ fontSize: "0.72rem", color: "var(--muted-foreground)" }}>
                                                <Mono>{m.user_id}</Mono>
                                            </span>
                                        </div>
                                    ),
                                },
                                {
                                    key: "role",
                                    header: t("organizations.role"),
                                    render: (m: OrgMember) => (
                                        <select
                                            className="form-select"
                                            value={m.role}
                                            onChange={(e) => void handleRoleChange(m.user_id, e.target.value)}
                                            style={{ width: "130px", padding: "0.25rem 0.5rem" }}
                                        >
                                            <option value="member">{t("organizations.roleMember")}</option>
                                            <option value="org_admin">{t("organizations.roleAdmin")}</option>
                                        </select>
                                    ),
                                },
                                {
                                    key: "actions",
                                    header: "",
                                    align: "right",
                                    render: (m: OrgMember) => (
                                        <Button
                                            variant="danger"
                                            icon={<Trash2 style={{ width: "13px", height: "13px" }} />}
                                            onClick={() => void handleRemoveMember(m.user_id)}
                                        />
                                    ),
                                },
                            ]}
                            data={members}
                            rowKey={(m) => m.user_id}
                        />
                    )}
                </div>
            </Modal>
        </div>
    );
}
