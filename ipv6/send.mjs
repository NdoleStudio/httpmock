export async function readProbeResponse(response) {
  const reason =
    response.statusText ||
    (response.status === 405 ? "Method Not Allowed" : "");
  const status = reason
    ? `"${reason}" (${response.status})`
    : `HTTP ${response.status}`;
  const apiError = new Error(
    `Our API responded with ${status}. This is a problem on our end. Please try again later.`,
  );
  if (!response.headers.get("content-type")?.includes("application/json")) {
    throw apiError;
  }
  let result;
  try {
    result = await response.json();
  } catch (error) {
    if (!(error instanceof SyntaxError)) throw error;
    throw apiError;
  }
  if (!response.ok) {
    if (Array.isArray(result?.errors)) {
      throw Object.assign(new Error("Correct the highlighted fields."), {
        issues: result.errors,
      });
    }
    if (result?.message && response.status !== 405)
      throw new Error(result.message);
    throw apiError;
  }
  if (!["response", "failure"].includes(result?.outcome)) throw apiError;
  return result;
}

export function createSender({ begin, token, post, success, failure, end }) {
  let busy = false;
  return async (input) => {
    if (busy) return;
    busy = true;
    try {
      begin();
      success(await post({ ...input, token: await token() }));
    } catch (error) {
      failure(error);
    } finally {
      busy = false;
      end();
    }
  };
}
