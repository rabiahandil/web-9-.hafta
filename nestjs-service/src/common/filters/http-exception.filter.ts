import { ExceptionFilter, Catch, ArgumentsHost, HttpException, HttpStatus } from '@nestjs/common';
import { Response, Request } from 'express';

@Catch()
export class HttpErrorFilter implements ExceptionFilter {
  catch(exception: Error, host: ArgumentsHost) {
    const ctx = host.switchToHttp();
    const response = ctx.getResponse<Response>();
    const request = ctx.getRequest<Request>();
    
    // Check if GraphQL context before reading request.url
    const isGraphQL = !request.url;

    const status =
      exception instanceof HttpException
        ? exception.getStatus()
        : HttpStatus.INTERNAL_SERVER_ERROR;

    const errorResponse = {
      type: `https://campusconnect.local/errors/${status}`,
      title: exception instanceof HttpException ? exception.name : 'Internal Server Error',
      status,
      detail: exception.message || 'Unexpected error occurred',
      instance: isGraphQL ? '/graphql' : request.url,
    };

    if (exception instanceof HttpException) {
      const resp = exception.getResponse();
      if (typeof resp === 'string') {
        errorResponse.detail = resp;
      } else if (typeof resp === 'object' && resp !== null) {
        errorResponse.detail = (resp as any).message || JSON.stringify(resp);
      }
    }

    if (isGraphQL) {
      // In GraphQL, throwing the error allows Apollo router to handle it properly, 
      // but if we want to return a strict RFC7807 format we can throw an HttpException
      // with our formatted body. However, let's keep it simple for now. 
      // NestJS will automatically convert HttpExceptions to GraphQL errors.
      // But to force the RFC 7807 structure in the GraphQL errors 'extensions: { response: { ... } }'
      if (exception instanceof HttpException) {
         throw exception;
      }
      throw new HttpException(errorResponse, status);
    } else {
      response.status(status).json(errorResponse);
    }
  }
}
