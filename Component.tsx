// Admin management page (registered as a `route` plugin at /legal-admin).
//
// For each document it shows: an on/off "require agreement" switch, the list of
// published versions (number, publish timestamp, copy-markdown button), a
// Markdown editor to compose the next version, and a Publish action gated behind
// an irreversible-confirmation modal. All admin endpoints are protected by
// Answer's AdminAuth middleware server-side; a 401/403 renders an access notice.

import React, { useCallback, useEffect, useState } from 'react';
import {
  Alert,
  Badge,
  Button,
  Card,
  Container,
  Form,
  Modal,
  Spinner,
  Table,
} from 'react-bootstrap';

import { API, apiGet, apiPost } from './api';

interface Version {
  version: number;
  markdown: string;
  published_at: number;
}

interface AdminDoc {
  doc: string;
  title: string;
  required: boolean;
  latest: number;
  versions: Version[];
}

const fmt = (ts: number): string => {
  if (!ts) {
    return '';
  }
  try {
    return new Date(ts * 1000).toLocaleString();
  } catch {
    return String(ts);
  }
};

const Component: React.FC = () => {
  const [docs, setDocs] = useState<AdminDoc[]>([]);
  const [loading, setLoading] = useState(true);
  const [denied, setDenied] = useState(false);
  const [drafts, setDrafts] = useState<Record<string, string>>({});
  const [preview, setPreview] = useState<Record<string, boolean>>({});
  const [copied, setCopied] = useState('');
  const [confirmDoc, setConfirmDoc] = useState<AdminDoc | null>(null);
  const [publishing, setPublishing] = useState(false);

  const load = useCallback(async () => {
    setLoading(true);
    try {
      const res = await apiGet(API.adminDocuments);
      if (res.status === 401 || res.status === 403) {
        setDenied(true);
        setLoading(false);
        return;
      }
      const data = await res.json();
      setDocs(Array.isArray(data?.documents) ? data.documents : []);
      setDenied(false);
    } catch {
      // ignore; a spinner/empty state is acceptable here
    }
    setLoading(false);
  }, []);

  useEffect(() => {
    load();
  }, [load]);

  const toggleRequired = async (doc: AdminDoc, value: boolean) => {
    await apiPost(API.adminRequired(doc.doc), { required: value });
    await load();
  };

  const copy = async (key: string, text: string) => {
    try {
      await navigator.clipboard.writeText(text);
    } catch {
      const ta = document.createElement('textarea');
      ta.value = text;
      document.body.appendChild(ta);
      ta.select();
      try {
        document.execCommand('copy');
      } catch {
        // best effort
      }
      document.body.removeChild(ta);
    }
    setCopied(key);
    window.setTimeout(() => setCopied(''), 1500);
  };

  const publish = async () => {
    if (!confirmDoc) {
      return;
    }
    const markdown = drafts[confirmDoc.doc] || '';
    setPublishing(true);
    try {
      const res = await apiPost(API.adminVersions(confirmDoc.doc), { markdown });
      if (res.ok) {
        setDrafts((s) => ({ ...s, [confirmDoc.doc]: '' }));
        setConfirmDoc(null);
        await load();
      }
    } finally {
      setPublishing(false);
    }
  };

  if (loading) {
    return (
      <Container className="py-5 text-center">
        <Spinner animation="border" />
      </Container>
    );
  }

  if (denied) {
    return (
      <Container className="py-5" style={{ maxWidth: 720 }}>
        <Alert variant="danger">
          You need administrator access to manage legal documents.
        </Alert>
      </Container>
    );
  }

  return (
    <Container className="py-4" style={{ maxWidth: 900 }}>
      <h3 className="mb-1">Terms &amp; Data Privacy</h3>
      <p className="text-secondary">
        Manage the documents users must agree to. Publishing a version is
        permanent and immediately becomes the version users must accept.
      </p>

      {docs.map((doc) => {
        const nextVersion = doc.latest + 1;
        const draft = drafts[doc.doc] || '';
        const showPreview = !!preview[doc.doc];
        const ordered = [...doc.versions].sort((a, b) => b.version - a.version);

        return (
          <Card className="mb-4" key={doc.doc}>
            <Card.Header className="d-flex justify-content-between align-items-center">
              <span className="fw-bold">{doc.title}</span>
              <Form.Check
                type="switch"
                id={`tandc-dpp-req-${doc.doc}`}
                label="Require agreement"
                checked={doc.required}
                onChange={(e) => toggleRequired(doc, e.target.checked)}
              />
            </Card.Header>
            <Card.Body>
              <h6 className="mb-2">Versions</h6>
              {ordered.length === 0 ? (
                <p className="text-secondary small mb-0">
                  No versions published yet.
                </p>
              ) : (
                <Table size="sm" hover responsive className="align-middle">
                  <thead>
                    <tr>
                      <th style={{ width: 110 }}>Version</th>
                      <th>Published</th>
                      <th style={{ width: 150 }} />
                    </tr>
                  </thead>
                  <tbody>
                    {ordered.map((v) => (
                      <tr key={v.version}>
                        <td>
                          <Badge bg={v.version === doc.latest ? 'primary' : 'secondary'}>
                            {v.version}
                          </Badge>
                          {v.version === doc.latest && (
                            <span className="ms-2 small text-secondary">current</span>
                          )}
                        </td>
                        <td className="small">{fmt(v.published_at)}</td>
                        <td className="text-end">
                          <Button
                            size="sm"
                            variant="outline-secondary"
                            onClick={() => copy(`${doc.doc}-${v.version}`, v.markdown)}>
                            {copied === `${doc.doc}-${v.version}`
                              ? 'Copied!'
                              : 'Copy markdown'}
                          </Button>
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </Table>
              )}

              <hr />
              <div className="d-flex justify-content-between align-items-center mb-2">
                <h6 className="mb-0">Add version {nextVersion}</h6>
                <Button
                  size="sm"
                  variant="link"
                  className="p-0"
                  onClick={() =>
                    setPreview((s) => ({ ...s, [doc.doc]: !showPreview }))
                  }>
                  {showPreview ? 'Edit' : 'Preview'}
                </Button>
              </div>

              {showPreview ? (
                <div
                  style={{
                    border: '1px solid var(--bs-border-color, #dee2e6)',
                    borderRadius: 6,
                    padding: '0.75rem',
                    minHeight: 180,
                    whiteSpace: 'pre-wrap',
                    wordBreak: 'break-word',
                    background: 'var(--bs-tertiary-bg, #f8f9fa)',
                  }}>
                  {draft || (
                    <span className="text-secondary">Nothing to preview.</span>
                  )}
                </div>
              ) : (
                <Form.Control
                  as="textarea"
                  rows={10}
                  className="font-monospace small"
                  placeholder="Write the document in Markdown…"
                  value={draft}
                  onChange={(e) =>
                    setDrafts((s) => ({ ...s, [doc.doc]: e.target.value }))
                  }
                />
              )}

              <div className="text-end mt-2">
                <Button
                  variant="primary"
                  disabled={!draft.trim()}
                  onClick={() => setConfirmDoc(doc)}>
                  Publish version {nextVersion}
                </Button>
              </div>
            </Card.Body>
          </Card>
        );
      })}

      <Modal
        show={!!confirmDoc}
        onHide={() => (publishing ? undefined : setConfirmDoc(null))}
        centered>
        <Modal.Header closeButton={!publishing}>
          <Modal.Title>Publish version?</Modal.Title>
        </Modal.Header>
        <Modal.Body>
          {confirmDoc && (
            <>
              You are about to publish{' '}
              <strong>version {confirmDoc.latest + 1}</strong> of{' '}
              <strong>{confirmDoc.title}</strong>. It immediately becomes the
              current version that users must agree to.{' '}
              <strong>Publishing is permanent and cannot be undone.</strong>
            </>
          )}
        </Modal.Body>
        <Modal.Footer>
          <Button
            variant="secondary"
            onClick={() => setConfirmDoc(null)}
            disabled={publishing}>
            Cancel
          </Button>
          <Button variant="danger" onClick={publish} disabled={publishing}>
            {publishing ? 'Publishing…' : 'Yes, publish'}
          </Button>
        </Modal.Footer>
      </Modal>
    </Container>
  );
};

export default Component;
