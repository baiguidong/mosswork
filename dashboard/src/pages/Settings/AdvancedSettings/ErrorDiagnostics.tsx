import { useEffect, useState } from "react";
import { Alert, Button, Collapse, Space, Typography } from "antd";
import { useTranslation } from "react-i18next";
import {
  getErrorDiagnostics,
  type ServerDiagnostic,
} from "../../../api/modules/errorDiagnostics";
import { clientDiagnostics } from "../../../utils/errorDiagnostics";
import { useServerTimezone } from "../../../hooks/useServerTimezone";
import { formatServerDateTime } from "../../../utils/formatMessageTime";

export default function ErrorDiagnostics() {
  const { t } = useTranslation();
  const timeZone = useServerTimezone();
  const [server, setServer] = useState<ServerDiagnostic[]>([]);
  const [client, setClient] = useState(clientDiagnostics);
  const [failure, setFailure] = useState("");
  const [loading, setLoading] = useState(false);
  const refresh = async () => {
    setLoading(true);
    setFailure("");
    try {
      setServer(await getErrorDiagnostics());
    } catch (error) {
      setFailure(error instanceof Error ? error.message : String(error));
    } finally {
      setClient(clientDiagnostics());
      setLoading(false);
    }
  };
  useEffect(() => {
    void refresh();
  }, []);
  const items = [
    ...server.map((item) => ({
      key: item.diagnostic_id,
      label: `${formatServerDateTime(item.timestamp, timeZone)} · ${
        item.logger
      } · ${item.diagnostic_id}`,
      children: (
        <>
          <Typography.Text
            copyable
          >{`request_id=${item.request_id}`}</Typography.Text>
          <pre style={{ whiteSpace: "pre-wrap", overflowWrap: "anywhere" }}>
            {item.text}
          </pre>
          {item.truncated && (
            <Alert message={t("errorDiagnostics.truncated")} type="warning" />
          )}
        </>
      ),
    })),
    ...client.map((item, index) => ({
      key: `client-${index}`,
      label: `${formatServerDateTime(item.timestamp / 1000, timeZone)} · ${t(
        "errorDiagnostics.client",
      )}`,
      children: (
        <pre style={{ whiteSpace: "pre-wrap", overflowWrap: "anywhere" }}>
          {item.text}
        </pre>
      ),
    })),
  ];
  return (
    <Space direction="vertical" style={{ width: "100%" }}>
      <Typography.Title level={4}>
        {t("errorDiagnostics.title")}
      </Typography.Title>
      <Typography.Paragraph>
        {t("errorDiagnostics.description")}
      </Typography.Paragraph>
      <Button loading={loading} onClick={() => void refresh()}>
        {t("errorDiagnostics.refresh")}
      </Button>
      {failure && <Alert type="error" message={failure} />}
      {items.length ? (
        <Collapse items={items} />
      ) : (
        <Typography.Text>{t("errorDiagnostics.empty")}</Typography.Text>
      )}
    </Space>
  );
}
