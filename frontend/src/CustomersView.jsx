import { useState } from "react";

const EMPTY = { name: "", email: "", phone: "" };

export const customerLabel = (c) =>
  c.memberNumber ? `${c.name} (#${c.memberNumber})` : c.name;

function matches(customer, query) {
  const q = query.trim().toLowerCase();
  if (!q) return true;
  return [
    customer.name,
    customer.email,
    customer.phone,
    String(customer.memberNumber || ""),
  ].some((v) => v?.toLowerCase().includes(q));
}

export default function CustomersView({
  customers,
  tapesOut,
  onCreate,
  onUpdate,
  onDeactivate,
  onReactivate,
  onRentFor,
}) {
  const [form, setForm] = useState(EMPTY);
  const [query, setQuery] = useState("");
  const [showInactive, setShowInactive] = useState(false);
  const [editingId, setEditingId] = useState(null);
  const set = (field) => (e) => setForm({ ...form, [field]: e.target.value });

  async function submit(e) {
    e.preventDefault();
    if (await onCreate(form)) setForm(EMPTY);
  }

  const visible = customers
    .filter((c) => showInactive || !c.deactivatedAt)
    .filter((c) => matches(c, query))
    .sort((a, b) => a.name.localeCompare(b.name));

  return (
    <div className="admin customers">
      <section>
        <h2>
          <i className="fa-solid fa-user-plus" /> New customer
        </h2>
        <form className="add-form" onSubmit={submit}>
          <label className="grow">
            Name
            <input value={form.name} onChange={set("name")} required />
          </label>
          <label className="grow">
            Email
            <input type="email" value={form.email} onChange={set("email")} />
          </label>
          <label>
            Phone
            <input type="tel" value={form.phone} onChange={set("phone")} />
          </label>
          <button type="submit">
            <i className="fa-solid fa-plus" /> Add
          </button>
        </form>
      </section>

      <section>
        <h2>
          <i className="fa-solid fa-users" /> Customers
        </h2>
        <div className="list-tools">
          <label className="search">
            <i className="fa-solid fa-magnifying-glass" />
            <input
              placeholder="Name, email, phone or member #"
              value={query}
              onChange={(e) => setQuery(e.target.value)}
            />
          </label>
          <label className="checkbox">
            <input
              type="checkbox"
              checked={showInactive}
              onChange={(e) => setShowInactive(e.target.checked)}
            />
            Show deactivated
          </label>
        </div>

        <table className="catalogue">
          <thead>
            <tr>
              <th>Member #</th>
              <th>Name</th>
              <th>Email</th>
              <th>Phone</th>
              <th>Tapes out</th>
              <th />
            </tr>
          </thead>
          <tbody>
            {visible.map((c) =>
              editingId === c.id ? (
                <EditRow
                  key={c.id}
                  customer={c}
                  onSave={async (values) => {
                    if (await onUpdate(c.id, values)) setEditingId(null);
                  }}
                  onCancel={() => setEditingId(null)}
                />
              ) : (
                <CustomerRow
                  key={c.id}
                  customer={c}
                  out={tapesOut[c.id] ?? 0}
                  onEdit={() => setEditingId(c.id)}
                  onDeactivate={() => onDeactivate(c.id)}
                  onReactivate={() => onReactivate(c.id)}
                  onRentFor={() => onRentFor(c.id)}
                />
              ),
            )}
          </tbody>
        </table>
        {visible.length === 0 && <p className="none">No customers match</p>}
      </section>
    </div>
  );
}

function CustomerRow({
  customer,
  out,
  onEdit,
  onDeactivate,
  onReactivate,
  onRentFor,
}) {
  const inactive = Boolean(customer.deactivatedAt);
  return (
    <tr className={inactive ? "inactive" : ""}>
      <td className="member">{customer.memberNumber || "–"}</td>
      <td className="name">
        {customer.name}
        {inactive && <span className="tag">Deactivated</span>}
      </td>
      <td>{customer.email}</td>
      <td>{customer.phone}</td>
      <td>{out}</td>
      <td>
        <div className="actions">
          {!inactive && (
            <button onClick={onRentFor} title="Rent for this customer">
              <i className="fa-solid fa-ticket" />
            </button>
          )}
          <button onClick={onEdit} title="Edit">
            <i className="fa-solid fa-pen" />
          </button>
          {inactive ? (
            <button onClick={onReactivate} title="Reactivate">
              <i className="fa-solid fa-user-check" />
            </button>
          ) : (
            <button
              className="delete"
              onClick={() =>
                window.confirm(`Deactivate ${customer.name}?`) && onDeactivate()
              }
              disabled={out > 0}
              title={out > 0 ? "Customer still has tapes out" : "Deactivate"}
            >
              <i className="fa-solid fa-user-slash" />
            </button>
          )}
        </div>
      </td>
    </tr>
  );
}

function EditRow({ customer, onSave, onCancel }) {
  const [values, setValues] = useState({
    name: customer.name,
    email: customer.email,
    phone: customer.phone,
  });
  const set = (field) => (e) =>
    setValues({ ...values, [field]: e.target.value });
  const formId = `edit-${customer.id}`;

  return (
    <tr className="editing">
      <td className="member">{customer.memberNumber || "–"}</td>
      <td>
        <form
          id={formId}
          onSubmit={(e) => {
            e.preventDefault();
            onSave(values);
          }}
        />
        <input
          form={formId}
          value={values.name}
          onChange={set("name")}
          required
          autoFocus
        />
      </td>
      <td>
        <input
          form={formId}
          type="email"
          value={values.email}
          onChange={set("email")}
        />
      </td>
      <td>
        <input
          form={formId}
          type="tel"
          value={values.phone}
          onChange={set("phone")}
        />
      </td>
      <td />
      <td>
        <div className="actions">
          <button form={formId} type="submit" title="Save">
            <i className="fa-solid fa-floppy-disk" />
          </button>
          <button onClick={onCancel} title="Cancel">
            <i className="fa-solid fa-xmark" />
          </button>
        </div>
      </td>
    </tr>
  );
}
