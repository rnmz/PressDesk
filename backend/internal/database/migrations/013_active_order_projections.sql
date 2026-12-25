-- +goose Up
-- Keep gross and per-ad totals aligned with active order totals, and make
-- advertisement ordering deterministic when headlines match.
CREATE OR REPLACE VIEW pressdesk.order_cards AS
 SELECT o.id,o.version,o.number,o.customer_id AS "customerId",c.name AS customer,o.created,u.name AS operator,o.status,o.notes,
 COALESCE((SELECT jsonb_agg(jsonb_build_object('currency',currency,'amount',total::text,'scale',scale)) FROM
  (SELECT ai.currency,ai.scale,sum(ai.amount) AS total FROM pressdesk.ad_issues ai JOIN pressdesk.ads d ON d.id=ai.ad_id WHERE d.order_id=o.id AND ai.status NOT IN('cancelled','moved') GROUP BY ai.currency,ai.scale) m),'[]') AS "currencyTotals",
 COALESCE((SELECT jsonb_agg(jsonb_build_object('currency',currency,'amount',total::text,'scale',scale)) FROM
  (SELECT ai.currency,ai.scale,sum(ai.amount) AS total FROM pressdesk.ad_issues ai JOIN pressdesk.ads d ON d.id=ai.ad_id WHERE d.order_id=o.id AND d.kind='paid' AND ai.status NOT IN('cancelled','moved') GROUP BY ai.currency,ai.scale) m),'[]') AS gross,
 COALESCE((SELECT jsonb_agg(jsonb_build_object('previous',h.previous,'next',h.next,'reason',h.reason,'actor',u.name,'created',h.created) ORDER BY h.created,h.id) FROM pressdesk.order_status_history h JOIN pressdesk.users u ON u.id=h.actor WHERE h.order_id=o.id),'[]') AS history,
 COALESCE((SELECT jsonb_agg(a.card ORDER BY a.headline,a.id) FROM (
  SELECT d.headline,d.id,jsonb_build_object('adId',d.id,'kind',d.kind,'headline',d.headline,'body',d.body,'contacts',d.contacts,'category',d.category,'notes',d.notes,'publication',p.name,'publicationId',d.publication_id,'blockId',d.block_id,'block',d.block_name,'width',d.width,'height',d.height,
  'amount',(SELECT COALESCE(sum(ai.amount),0)::text FROM pressdesk.ad_issues ai WHERE ai.ad_id=d.id AND ai.status NOT IN('cancelled','moved')),'currency',d.currency,'scale',d.scale,'freeReason',d.free_reason,
  'issues',(SELECT COALESCE(jsonb_agg(jsonb_build_object('id',i.id,'appearanceId',ai.id,'date',i.issue_date,'number',i.number,'prefix',i.prefix,'status',ai.status,'issueStatus',i.status,'issuePublished',(i.status='published' OR EXISTS(SELECT 1 FROM pressdesk.issue_history ih WHERE ih.issue_id=i.id AND ih.status='published')),'version',ai.version,'amount',ai.amount::text,'currency',ai.currency,'scale',ai.scale,'tariffEffective',coalesce(to_char(ai.tariff_effective,'YYYY-MM-DD'),''),'tariffRevision',ai.tariff_revision,'history',(SELECT coalesce(jsonb_agg(jsonb_build_object('previous',h.previous,'next',h.next,'reason',h.reason,'actor',u.name,'created',h.created) ORDER BY h.created,h.id),'[]') FROM pressdesk.ad_issue_history h JOIN pressdesk.users u ON u.id=h.actor WHERE h.appearance_id=ai.id)) ORDER BY i.issue_date,i.id),'[]')
  FROM pressdesk.ad_issues ai JOIN pressdesk.issues i ON i.id=ai.issue_id WHERE ai.ad_id=d.id)) AS card
  FROM pressdesk.ads d JOIN pressdesk.publications p ON p.id=d.publication_id WHERE d.order_id=o.id
 ) a),'[]') AS ads
 FROM pressdesk.orders o JOIN pressdesk.customers c ON c.id=o.customer_id JOIN pressdesk.users u ON u.id=o.actor;

-- +goose Down
CREATE OR REPLACE VIEW pressdesk.order_cards AS
 SELECT o.id,o.version,o.number,o.customer_id AS "customerId",c.name AS customer,o.created,u.name AS operator,o.status,o.notes,
 COALESCE((SELECT jsonb_agg(jsonb_build_object('currency',currency,'amount',total::text,'scale',scale)) FROM
  (SELECT ai.currency,ai.scale,sum(ai.amount) AS total FROM pressdesk.ad_issues ai JOIN pressdesk.ads d ON d.id=ai.ad_id WHERE d.order_id=o.id AND ai.status NOT IN('cancelled','moved') GROUP BY ai.currency,ai.scale) m),'[]') AS "currencyTotals",
 COALESCE((SELECT jsonb_agg(jsonb_build_object('currency',currency,'amount',total::text,'scale',scale)) FROM
  (SELECT ai.currency,ai.scale,sum(ai.amount) AS total FROM pressdesk.ad_issues ai JOIN pressdesk.ads d ON d.id=ai.ad_id WHERE d.order_id=o.id AND d.kind='paid' GROUP BY ai.currency,ai.scale) m),'[]') AS gross,
 COALESCE((SELECT jsonb_agg(jsonb_build_object('previous',h.previous,'next',h.next,'reason',h.reason,'actor',u.name,'created',h.created) ORDER BY h.created,h.id) FROM pressdesk.order_status_history h JOIN pressdesk.users u ON u.id=h.actor WHERE h.order_id=o.id),'[]') AS history,
 COALESCE((SELECT jsonb_agg(a.card ORDER BY a.headline) FROM (
  SELECT d.headline,jsonb_build_object('adId',d.id,'kind',d.kind,'headline',d.headline,'body',d.body,'contacts',d.contacts,'category',d.category,'notes',d.notes,'publication',p.name,'publicationId',d.publication_id,'blockId',d.block_id,'block',d.block_name,'width',d.width,'height',d.height,
  'amount',(SELECT COALESCE(sum(ai.amount),0)::text FROM pressdesk.ad_issues ai WHERE ai.ad_id=d.id),'currency',d.currency,'scale',d.scale,'freeReason',d.free_reason,
  'issues',(SELECT COALESCE(jsonb_agg(jsonb_build_object('id',i.id,'appearanceId',ai.id,'date',i.issue_date,'number',i.number,'prefix',i.prefix,'status',ai.status,'issueStatus',i.status,'issuePublished',(i.status='published' OR EXISTS(SELECT 1 FROM pressdesk.issue_history ih WHERE ih.issue_id=i.id AND ih.status='published')),'version',ai.version,'amount',ai.amount::text,'currency',ai.currency,'scale',ai.scale,'tariffEffective',coalesce(to_char(ai.tariff_effective,'YYYY-MM-DD'),''),'tariffRevision',ai.tariff_revision,'history',(SELECT coalesce(jsonb_agg(jsonb_build_object('previous',h.previous,'next',h.next,'reason',h.reason,'actor',u.name,'created',h.created) ORDER BY h.created,h.id),'[]') FROM pressdesk.ad_issue_history h JOIN pressdesk.users u ON u.id=h.actor WHERE h.appearance_id=ai.id)) ORDER BY i.issue_date,i.id),'[]')
  FROM pressdesk.ad_issues ai JOIN pressdesk.issues i ON i.id=ai.issue_id WHERE ai.ad_id=d.id)) AS card
  FROM pressdesk.ads d JOIN pressdesk.publications p ON p.id=d.publication_id WHERE d.order_id=o.id
 ) a),'[]') AS ads
 FROM pressdesk.orders o JOIN pressdesk.customers c ON c.id=o.customer_id JOIN pressdesk.users u ON u.id=o.actor;
