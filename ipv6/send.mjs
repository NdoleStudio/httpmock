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
