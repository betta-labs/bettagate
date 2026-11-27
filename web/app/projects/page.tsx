"use client";

import React, { useCallback, useEffect, useState } from "react";
import { Plus, Trash2, FolderGit2, Users, Pencil } from "lucide-react";
import { api, getActiveOrgID, getErrorMessage, OrgMember, Project, ProjectMember } from "../../lib/api";
import {
    useToast,
    PageHeader,
    Card,
    Button,
    Modal,
    EmptyState,
    LoadingSpinner,
} from "../../components/ui";
import { DataTable, Mono, StatusPill } from "../../components/gateway";
import { useI18n } from "../../lib/i18n";

export default function ProjectsPage() {
    const { t } = useI18n();
    const [projects, setProjects] = useState<Project[]>([]);
    const [name, setName] = useState("");
    const [type, setType] = useState("team");
    const [description, setDescription] = useState("");
    const [loading, setLoading] = useState(true);
    const [showModal, setShowModal] = useState(false);
    const [submitting, setSubmitting] = useState(false);
    const toast = useToast();

    // Edit project modal
    const [editingProj, setEditingProj] = useState<Project | null>(null);
    const [editName, setEditName] = useState("");
    const [editType, setEditType] = useState("team");
    const [editDesc, setEditDesc] = useState("");

    // Project members modal
    const [memberProj, setMemberProj] = useState<Project | null>(null);
    const [members, setMembers] = useState<ProjectMember[]>([]);
    const [orgMembers, setOrgMembers] = useState<OrgMember[]>([]);
    const [membersLoading, setMembersLoading] = useState(false);
    const [newUserId, setNewUserId] = useState("");
    const [newRole, setNewRole] = useState("member");

    const load = useCallback(async () => {
        setLoading(true);
        try {
            const data = await api.getProjects();
            setProjects(data);
        } catch (err: unknown) {
            toast.error(getErrorMessage(err, t("common.error")));
        } finally {
            setLoading(false);
        }
    }, [toast, t]);

    useEffect(() => {
        void load();
    }, [load]);

    const handleCreate = async (e: React.FormEvent) => {
        e.preventDefault();
        if (!name.trim()) return;
        setSubmitting(true);
        try {
            await api.createProject({
                name: name.trim(),
                ...(type ? { type: type.trim() } : {}),
                ...(description ? { description: description.trim() } : {}),
            });
            toast.success(t("projects.created"));
            setName("");
            setType("team");
            setDescription("");
            setShowModal(false);
            void load();
        } catch (err: unknown) {
            toast.error(getErrorMessage(err, t("common.error")));
        } finally {
            setSubmitting(false);
        }
    };

    const handleUpdate = async (e: React.FormEvent) => {
        e.preventDefault();
        if (!editingProj || !editName.trim()) return;
        try {
            await api.updateProject(editingProj.id, {
                name: editName.trim(),
                type: editType,
                description: editDesc.trim(),
                status: editingProj.status || "active",
            });
            toast.success(t("common.saved"));
            setEditingProj(null);
            void load();
        } catch (err: unknown) {
            toast.error(getErrorMessage(err, t("common.error")));
        }
    };

    const handleDelete = async (proj: Project) => {
        if (!window.confirm(t("projects.deleteConfirm").replace("{name}", proj.name))) {
            return;
        }
        try {
            await api.deleteProject(proj.id);
            toast.success(t("common.deleted"));
            void load();
        } catch (err: unknown) {
            toast.error(getErrorMessage(err, t("common.deleteFailed")));
        }
    };

    const openMembers = async (proj: Project) => {
        setMemberProj(proj);
        setMembersLoading(true);
        try {
            const [pm, om] = await Promise.all([
                api.getProjectMembers(proj.id),
                api.getOrgMembers(proj.organization_id || getActiveOrgID()).catch(() => [] as OrgMember[]),
            ]);
            setMembers(pm);
            setOrgMembers(om);
        } catch (err: unknown) {
            toast.error(getErrorMessage(err));
            setMembers([]);
        } finally {
            setMembersLoading(false);
        }
    };

    const handleAddMember = async (e: React.FormEvent) => {
        e.preventDefault();
        if (!memberProj || !newUserId.trim()) return;
        try {
            await api.addProjectMember(memberProj.id, { user_id: newUserId.trim(), role: newRole });
            toast.success(t("common.saved"));
            setNewUserId("");
            setMembers(await api.getProjectMembers(memberProj.id));
        } catch (err: unknown) {
            toast.error(getErrorMessage(err));
        }
    };

    const handleRemoveMember = async (userID: string) => {
        if (!memberProj) return;
        try {
            await api.removeProjectMember(memberProj.id, userID);
            toast.success(t("common.deleted"));
            setMembers(await api.getProjectMembers(memberProj.id));
        } catch (err: unknown) {
            toast.error(getErrorMessage(err));
        }
    };

    const columns = [
        {
            key: "name",
            header: t("projects.colName"),
            render: (p: Project) => (
                <div>
                    <div style={{ fontWeight: 600, color: "var(--foreground)" }}>{p.name}</div>
                    {p.description && (
                        <div style={{ fontSize: "0.75rem", color: "var(--muted-foreground)", marginTop: "2px" }}>
                            {p.description}
                        </div>
                    )}
                </div>
            ),
        },
        {
            key: "type",
            header: t("projects.colType"),
            render: (p: Project) => (
                <span
                    style={{
                        fontSize: "0.75rem",
                        background: "var(--surface-raised)",
                        padding: "2px 8px",
                        borderRadius: "4px",
                        border: "1px solid var(--border)",
                        display: "inline-block",
                    }}
                >
                    <Mono>{p.type || "project"}</Mono>
                </span>
            ),
        },
        {
            key: "status",
            header: t("projects.colStatus"),
            render: (p: Project) => (
                <StatusPill tone={p.status === "active" ? "success" : "neutral"} dot>
                    {p.status || "active"}
                </StatusPill>
            ),
        },
        {
            key: "actions",
            header: t("common.actions"),
            align: "right" as const,
            render: (p: Project) => (
                <div style={{ display: "inline-flex", gap: "0.4rem" }}>
                    <Button
                        variant="secondary"
                        icon={<Users style={{ width: "13px", height: "13px" }} />}
                        onClick={() => void openMembers(p)}
                    >
                        {t("projects.members")}
                    </Button>
                    <Button
                        variant="ghost"
                        icon={<Pencil style={{ width: "13px", height: "13px" }} />}
                        onClick={() => {
                            setEditingProj(p);
                            setEditName(p.name);
                            setEditType(p.type || "team");
                            setEditDesc(p.description || "");
                        }}
                    >
                        {t("providers.edit")}
                    </Button>
                    <Button
                        variant="danger"
                        icon={<Trash2 style={{ width: "13px", height: "13px" }} />}
                        onClick={() => void handleDelete(p)}
                    />
                </div>
            ),
        },
    ];

    return (
        <div>
            <PageHeader
                title={t("projects.title")}
                subtitle={t("projects.subtitle")}
                action={
                    <Button onClick={() => setShowModal(true)}>
                        <Plus style={{ width: "16px", height: "16px", marginRight: "0.4rem" }} />
                        {t("projects.create")}
                    </Button>
                }
            />

            <Card>
                {loading ? (
                    <LoadingSpinner />
                ) : projects.length === 0 ? (
                    <EmptyState
                        icon={<FolderGit2 style={{ width: "32px", height: "32px" }} />}
                        title={t("projects.emptyTitle")}
                        description={t("projects.emptyDesc")}
                        actionText={t("projects.create")}
                        onAction={() => setShowModal(true)}
                    />
                ) : (
                    <DataTable columns={columns} data={projects} rowKey={(p: Project) => p.id} />
                )}
            </Card>

            <Modal isOpen={showModal} onClose={() => setShowModal(false)} title={t("projects.create")}>
                <form onSubmit={handleCreate}>
                    <div className="form-group">
                        <label className="form-label">{t("projects.namePlaceholder")} *</label>
                        <input
                            className="form-input"
                            placeholder="search-team / internal-rag"
                            value={name}
                            onChange={(e) => setName(e.target.value)}
                            required
                        />
                    </div>
                    <div className="form-group">
                        <label className="form-label">{t("projects.typePlaceholder")}</label>
                        <select className="form-select" value={type} onChange={(e) => setType(e.target.value)}>
                            <option value="team">team</option>
                            <option value="service">service</option>
                            <option value="experiment">experiment</option>
                            <option value="other">other</option>
                        </select>
                    </div>
                    <div className="form-group">
                        <label className="form-label">{t("common.description")}</label>
                        <input
                            className="form-input"
                            value={description}
                            onChange={(e) => setDescription(e.target.value)}
                        />
                    </div>
                    <div style={{ display: "flex", justifyContent: "flex-end", gap: "0.5rem", marginTop: "1.5rem" }}>
                        <Button variant="secondary" type="button" onClick={() => setShowModal(false)}>
                            {t("common.cancel")}
                        </Button>
                        <Button variant="primary" type="submit" disabled={submitting || !name.trim()}>
                            {submitting ? t("common.saving") : t("common.create")}
                        </Button>
                    </div>
                </form>
            </Modal>

            <Modal isOpen={!!editingProj} onClose={() => setEditingProj(null)} title={t("projects.editTitle")}>
                <form onSubmit={handleUpdate}>
                    <div className="form-group">
                        <label className="form-label">{t("projects.colName")}</label>
                        <input className="form-input" value={editName} onChange={(e) => setEditName(e.target.value)} required />
                    </div>
                    <div className="form-group">
                        <label className="form-label">{t("projects.colType")}</label>
                        <select className="form-select" value={editType} onChange={(e) => setEditType(e.target.value)}>
                            <option value="team">team</option>
                            <option value="service">service</option>
                            <option value="experiment">experiment</option>
                            <option value="other">other</option>
                        </select>
                    </div>
                    <div className="form-group">
                        <label className="form-label">{t("common.description")}</label>
                        <input className="form-input" value={editDesc} onChange={(e) => setEditDesc(e.target.value)} />
                    </div>
                    <div style={{ display: "flex", justifyContent: "flex-end", gap: "0.5rem", marginTop: "1.5rem" }}>
                        <Button variant="secondary" type="button" onClick={() => setEditingProj(null)}>
                            {t("common.cancel")}
                        </Button>
                        <Button variant="primary" type="submit">
                            {t("common.save")}
                        </Button>
                    </div>
                </form>
            </Modal>

            <Modal
                isOpen={!!memberProj}
                onClose={() => setMemberProj(null)}
                title={`${t("projects.membersTitle")} — ${memberProj?.name || ""}`}
                maxWidth="620px"
            >
                <div style={{ display: "flex", flexDirection: "column", gap: "1rem" }}>
                    <form onSubmit={handleAddMember} style={{ display: "grid", gridTemplateColumns: "2fr 1fr auto", gap: "0.6rem" }}>
                        {orgMembers.length > 0 ? (
                            <select className="form-select" value={newUserId} onChange={(e) => setNewUserId(e.target.value)} required>
                                <option value="">{t("projects.userIdPlaceholder")}</option>
                                {orgMembers.map((m) => (
                                    <option key={m.user_id} value={m.user_id}>
                                        {m.email} ({m.role})
                                    </option>
                                ))}
                            </select>
                        ) : (
                            <input
                                className="input"
                                placeholder={t("projects.userIdPlaceholder")}
                                value={newUserId}
                                onChange={(e) => setNewUserId(e.target.value)}
                                required
                            />
                        )}
                        <select className="form-select" value={newRole} onChange={(e) => setNewRole(e.target.value)}>
                            <option value="member">{t("projects.roleMember")}</option>
                            <option value="leader">{t("projects.roleLeader")}</option>
                        </select>
                        <Button type="submit" variant="primary" icon={<Plus style={{ width: "14px", height: "14px" }} />}>
                            {t("projects.addMember")}
                        </Button>
                    </form>

                    {membersLoading ? (
                        <LoadingSpinner />
                    ) : members.length === 0 ? (
                        <p style={{ color: "var(--muted-foreground)", fontSize: "0.85rem", textAlign: "center", padding: "1.5rem 0" }}>
                            {t("projects.noMembers")}
                        </p>
                    ) : (
                        <DataTable
                            columns={[
                                {
                                    key: "user",
                                    header: "User",
                                    render: (pm: ProjectMember) => {
                                        const found = orgMembers.find((om) => om.user_id === pm.user_id);
                                        return (
                                            <div>
                                                {found && <div style={{ fontWeight: 500 }}>{found.email}</div>}
                                                <span style={{ fontSize: "0.75rem" }}>
                                                    <Mono>{pm.user_id}</Mono>
                                                </span>
                                            </div>
                                        );
                                    },
                                },
                                {
                                    key: "role",
                                    header: t("organizations.role"),
                                    render: (pm: ProjectMember) => (
                                        <StatusPill tone={pm.role === "leader" ? "info" : "neutral"}>
                                            {pm.role}
                                        </StatusPill>
                                    ),
                                },
                                {
                                    key: "actions",
                                    header: "",
                                    align: "right",
                                    render: (pm: ProjectMember) => (
                                        <Button
                                            variant="danger"
                                            icon={<Trash2 style={{ width: "13px", height: "13px" }} />}
                                            onClick={() => void handleRemoveMember(pm.user_id)}
                                        />
                                    ),
                                },
                            ]}
                            data={members}
                            rowKey={(pm) => pm.user_id}
                        />
                    )}
                </div>
            </Modal>
        </div>
    );
}
